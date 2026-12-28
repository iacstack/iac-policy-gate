package gate

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxSourceMapBytes   = 2 << 20
	maxSourceEntries    = 4096
	maxSourceBytes      = 2 << 20
	maxTotalSourceBytes = 64 << 20
)

var sourceDigestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
var sourcePathPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*\.tf$`)

// SourceProvenance is optional report-only metadata. An operator supplies the
// address-to-line association; Gate checks the plan and source bytes, not HCL
// semantics or the association itself. Never call this an inferred location.
type SourceProvenance struct {
	Status string `json:"status"`
	Kind   string `json:"kind,omitempty"`
	Reason string `json:"reason"`
}

type sourceEntry struct {
	ResourceAddress string `json:"resource_address"`
	Attribute       string `json:"attribute,omitempty"`
	URI             string `json:"uri"`
	SourceDigest    string `json:"source_digest"`
	StartLine       int    `json:"start_line"`
}

type sourceKey struct{ address, attribute string }

type sourceManifest struct {
	SchemaVersion string        `json:"schema_version"`
	PlanDigest    string        `json:"plan_digest"`
	Locations     []sourceEntry `json:"locations"`
}

type sourceMap struct {
	root             *os.Root
	digest           string
	entries          map[sourceKey]sourceEntry
	planAddresses    map[string]int
	deposedAddresses map[string]bool
}

func validSourceURI(uri string) bool {
	if len(uri) > 512 || !sourcePathPattern.MatchString(uri) {
		return false
	}
	for _, part := range strings.Split(uri, "/") {
		// No traversal, hidden metadata/cache directories or Windows devices.
		if strings.HasPrefix(part, ".") || !filepath.IsLocal(part) {
			return false
		}
	}
	return true
}

func limitedRegularFile(f *os.File, limit int) ([]byte, error) {
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > int64(limit) {
		return nil, errors.New("expected a bounded regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil || len(data) > limit {
		return nil, errors.New("cannot read bounded file")
	}
	return data, nil
}

// encoding/json accepts case-insensitive field matches. Check the exact
// shape first so alternate spellings and null attributes cannot override a key.
func exactSourceMapShape(doc map[string]any) bool {
	if len(doc) != 3 {
		return false
	}
	_, versionOK := doc["schema_version"].(string)
	_, digestOK := doc["plan_digest"].(string)
	locations, locationsOK := doc["locations"].([]any)
	if !versionOK || !digestOK || !locationsOK || len(locations) > maxSourceEntries {
		return false
	}
	for _, item := range locations {
		entry, ok := item.(map[string]any)
		if !ok || len(entry) < 4 || len(entry) > 5 {
			return false
		}
		for _, field := range []string{"resource_address", "uri", "source_digest"} {
			if _, ok := entry[field].(string); !ok {
				return false
			}
		}
		if _, ok := entry["start_line"].(json.Number); !ok {
			return false
		}
		if len(entry) == 5 {
			if _, ok := entry["attribute"].(string); !ok {
				return false
			}
		}
	}
	return true
}

func openSourceMap(path, sourceRoot, planDigest string, plan map[string]any) (*sourceMap, error) {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("source map must be a regular non-symlink file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.New("cannot open source map")
	}
	defer f.Close()
	data, err := limitedRegularFile(f, maxSourceMapBytes)
	if err != nil {
		return nil, errors.New("cannot read bounded source map")
	}
	// The IAM offset reader already rejects duplicate keys recursively; use
	// only its JSON-object validation, then decode this distinct typed schema.
	if doc, _ := decodeIAM(data); !exactSourceMapShape(doc) {
		return nil, errors.New("invalid or ambiguous source map")
	}
	var manifest sourceManifest
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&manifest) != nil || manifest.SchemaVersion != "1" ||
		manifest.Locations == nil || len(manifest.Locations) > maxSourceEntries ||
		!sourceDigestPattern.MatchString(manifest.PlanDigest) || manifest.PlanDigest != planDigest {
		return nil, errors.New("invalid source map schema or plan digest mismatch")
	}
	m := &sourceMap{digest: hash(data), entries: map[sourceKey]sourceEntry{}, planAddresses: map[string]int{}, deposedAddresses: map[string]bool{}}
	for _, e := range manifest.Locations {
		key := sourceKey{e.ResourceAddress, e.Attribute}
		if _, duplicate := m.entries[key]; duplicate || e.ResourceAddress == "" || len(e.ResourceAddress) > 1024 ||
			clean(e.ResourceAddress) != e.ResourceAddress || len(e.Attribute) > 256 || clean(e.Attribute) != e.Attribute ||
			!validSourceURI(e.URI) || !sourceDigestPattern.MatchString(e.SourceDigest) || e.StartLine < 1 {
			return nil, errors.New("invalid or duplicate source map entry")
		}
		m.entries[key] = e
	}
	changes, _ := plan["resource_changes"].([]any)
	for _, raw := range changes {
		rc, _ := raw.(map[string]any)
		address, ok := rc["address"].(string)
		if ok && clean(address) == address {
			m.planAddresses[address]++
			// An explicitly deposed object has no current configuration identity,
			// even when this is the only entry with its display address.
			if _, deposed := rc["deposed"]; deposed {
				m.deposedAddresses[address] = true
			}
		}
	}
	abs, err := filepath.Abs(sourceRoot)
	if err != nil {
		return nil, errors.New("cannot locate source root")
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil || resolved != abs {
		return nil, errors.New("source root must be an existing non-symlink directory")
	}
	m.root, err = os.OpenRoot(abs)
	if err != nil {
		return nil, errors.New("cannot open source root")
	}
	return m, nil
}

type verifiedSource struct {
	digest string
	lines  int
}

func (m *sourceMap) verifySource(uri string, remaining *int) verifiedSource {
	// Reject symlinks at every component. Root.Open also prevents an escape
	// if the path changes concurrently. Use a protected, immutable checkout.
	parts := strings.Split(uri, "/")
	for i := range parts {
		name := filepath.FromSlash(strings.Join(parts[:i+1], "/"))
		st, err := m.root.Lstat(name)
		if err != nil || st.Mode()&os.ModeSymlink != 0 ||
			(i < len(parts)-1 && !st.IsDir()) ||
			(i == len(parts)-1 && !st.Mode().IsRegular()) {
			return verifiedSource{}
		}
	}
	limit := min(maxSourceBytes, *remaining)
	if limit <= 0 {
		return verifiedSource{}
	}
	f, err := m.root.Open(filepath.FromSlash(uri))
	if err != nil {
		return verifiedSource{}
	}
	defer f.Close()
	data, err := limitedRegularFile(f, limit)
	if err != nil {
		return verifiedSource{}
	}
	*remaining -= len(data)
	if len(data) == 0 || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return verifiedSource{}
	}
	lines := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		lines++
	}
	return verifiedSource{hash(data), lines}
}

func (m *sourceMap) enrich(r *Report) {
	r.SourceMapDigest = m.digest
	cache := map[string]verifiedSource{}
	remaining := maxTotalSourceBytes
	valid := func(e sourceEntry) bool {
		v, ok := cache[e.URI]
		if !ok {
			v = m.verifySource(e.URI, &remaining)
			cache[e.URI] = v
		}
		return v.digest == e.SourceDigest && e.StartLine <= v.lines
	}
	for i := range r.Findings {
		f := &r.Findings[i]
		provenance := &SourceProvenance{Status: "unknown", Reason: "missing_metadata"}
		f.Provenance = provenance
		// Exact instance addresses only. Cleaning must not confuse an unsafe
		// source address with a different valid display address. A deposed
		// instance or duplicate also has no unique current source identity.
		if f.addressSanitized || m.deposedAddresses[f.ResourceAddress] || m.planAddresses[f.ResourceAddress] != 1 {
			provenance.Reason = "not_plan_resource"
			continue
		}
		e, ok := m.entries[sourceKey{f.ResourceAddress, f.Attribute}]
		if !ok && f.Attribute != "" {
			if block, exists := m.entries[sourceKey{f.ResourceAddress, ""}]; exists {
				if valid(block) {
					provenance.Status, provenance.Reason = "partial", "resource_only"
				} else {
					provenance.Reason = "source_unverified"
				}
			}
			continue
		}
		if !ok {
			continue
		}
		if !valid(e) {
			provenance.Reason = "source_unverified"
			continue
		}
		provenance.Status, provenance.Reason = "mapped", "exact_metadata"
		provenance.Kind = "operator_supplied_resource"
		if f.Attribute != "" {
			provenance.Kind = "operator_supplied_attribute"
		}
		f.Mapping = "mapped"
		f.Location = &Location{URI: e.URI, StartLine: e.StartLine}
		// Do not alter the original plan finding identity on enrichment.
	}
}
