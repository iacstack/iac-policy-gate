# Real engine-generated plans

Both snapshots were generated with `init -backend=false`, `plan -out=preview.bin`, and `show -json preview.bin` from this provider-free fixture:

```hcl
resource "terraform_data" "example" {
  input = "safe local fixture"
}
```

- `terraform-1.17.2.json`: Terraform 1.17.2.
- `opentofu-1.13.11.json`: OpenTofu 1.13.11.

Top-level timestamps were removed. No cloud account or provider was used. These exercise real plan parsing and the not-applicable result. The separate S3 JSON inputs in the parent directory are synthetic coverage of the policy's decision branches, not AWS runtime evidence.
