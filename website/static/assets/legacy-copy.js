// Copy examples inside collapsed, authored HTML details.
// Ordinary fenced Markdown commands use Docsy's own copy controls.
const pt = document.documentElement.lang.startsWith("pt");
const label = pt ? "Copiar" : "Copy";
const copied = pt ? "Copiado" : "Copied";
for (const button of document.querySelectorAll(".code .copy")) {
  const code = button.closest(".code").querySelector("pre code");
  if (!code) continue;
  button.textContent = label;
  button.setAttribute("aria-label", label);
  button.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(code.textContent);
      button.textContent = copied;
      setTimeout(() => { button.textContent = label; }, 1600);
    } catch {
      const range = document.createRange();
      range.selectNodeContents(code);
      const selection = getSelection();
      selection.removeAllRanges();
      selection.addRange(range);
      const pre = code.closest("pre");
      pre.tabIndex = 0;
      pre.focus();
    }
  });
}
