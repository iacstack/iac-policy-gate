for (const catalog of document.querySelectorAll('[data-catalog]')) {
  const search = catalog.querySelector('[data-catalog-query]');
  const severity = catalog.querySelector('[data-catalog-severity]');
  const rows = [...catalog.querySelectorAll('tbody tr')];
  const count = catalog.querySelector('[data-catalog-count]');
  const normalize = text => text.toLowerCase().normalize('NFD').replace(/\p{Diacritic}/gu, '');
  function filter() {
    const q = normalize(search.value.trim());
    let visible = 0;
    for (const row of rows) {
      const match = (!severity.value || row.dataset.severity === severity.value) &&
        (!q || normalize(row.textContent + ' ' + row.dataset.severity).includes(q));
      row.hidden = !match;
      visible += Number(match);
    }
    count.textContent = visible;
  }
  search.addEventListener('input', filter);
  severity.addEventListener('change', filter);
  filter();
}
