const form = document.querySelector('#filters');
if (form) {
  const cards = [...document.querySelectorAll('[data-card]')];
  const q = form.elements.q, institution = form.elements.institution, year = form.elements.year, sort = form.elements.sort;
  const params = new URLSearchParams(location.search);
  for (const field of [q, institution, year, sort]) if (params.has(field.name)) field.value = params.get(field.name);
  function apply(updateUrl = true) {
    const query = q.value.trim().toLocaleLowerCase('id');
    let count = 0;
    cards.sort((a,b) => sort.value === 'worth' ? (BigInt(a.dataset.worth) === BigInt(b.dataset.worth) ? 0 : BigInt(a.dataset.worth) > BigInt(b.dataset.worth) ? -1 : 1) : a.dataset.name.localeCompare(b.dataset.name, 'id'));
    for (const card of cards) {
      card.hidden = !(card.dataset.name.includes(query) && (!institution.value || card.dataset.institution === institution.value) && (!year.value || card.dataset.year === year.value));
      if (!card.hidden) count++;
      document.querySelector('#results').append(card);
    }
    document.querySelector('#result-count').textContent = `${count} pejabat dalam cakupan pilot`;
    document.querySelector('#empty').hidden = count !== 0;
    if (updateUrl) {
      const next = new URLSearchParams();
      for (const field of [q, institution, year, sort]) if (field.value && field.value !== 'name') next.set(field.name, field.value);
      history.replaceState(null, '', `${location.pathname}${next.size ? `?${next}` : ''}${location.hash}`);
    }
  }
  form.addEventListener('submit', event => { event.preventDefault(); apply(); });
  form.addEventListener('input', () => apply());
  document.querySelector('#reset').addEventListener('click', () => { form.reset(); apply(); q.focus(); });
  apply(false);
}
