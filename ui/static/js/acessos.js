(function () {
  var form = document.querySelector('[data-cascata]');
  if (!form) return;

  var campos = Array.prototype.slice.call(form.querySelectorAll('select[data-depende]'));

  function chaveDoPai(select) {
    var valores = select.dataset.depende.split(' ').map(function (id) {
      return document.getElementById(id).value;
    });
    return valores.every(Boolean) ? valores.join(':') : null;
  }

  function atualizar(select) {
    var chave = chaveDoPai(select);
    var escolhida = select.value;
    var valida = false;
    Array.prototype.forEach.call(select.options, function (opcao) {
      if (!opcao.value) return;
      var visivel = chave !== null && opcao.dataset.pai === chave;
      opcao.hidden = !visivel;
      opcao.disabled = !visivel;
      if (visivel && opcao.value === escolhida) valida = true;
    });
    if (!valida) select.value = '';
    select.disabled = chave === null;
  }

  function atualizarTodos() {
    campos.forEach(atualizar);
  }

  form.addEventListener('change', function (evento) {
    if (evento.target.tagName === 'SELECT') atualizarTodos();
  });
  atualizarTodos();
})();
