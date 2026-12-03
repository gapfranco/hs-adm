(function () {
    function valor(id) {
        const el = id ? document.getElementById(id) : null;
        return el ? el.value : '';
    }

    function filtrar(select, limpar) {
        const pai = valor(select.dataset.paiId);
        const avo = valor(select.dataset.avoId);
        for (const opcao of select.options) {
            if (!opcao.value) continue;
            let visivel = true;
            if (pai !== '') visivel = opcao.dataset.pai === pai;
            else if (avo !== '') visivel = opcao.dataset.avo === avo;
            opcao.hidden = !visivel;
            opcao.disabled = !visivel;
        }
        const escolhida = select.selectedOptions[0];
        if (limpar && escolhida && escolhida.disabled) {
            select.value = '';
            select.dispatchEvent(new Event('change', { bubbles: true }));
        }
    }

    const dependentes = Array.from(document.querySelectorAll('select[data-pai-id]'));

    for (const select of dependentes) {
        for (const id of [select.dataset.paiId, select.dataset.avoId]) {
            const origem = id ? document.getElementById(id) : null;
            if (origem) origem.addEventListener('change', () => filtrar(select, true));
        }
    }

    for (const select of dependentes) filtrar(select, false);
})();
