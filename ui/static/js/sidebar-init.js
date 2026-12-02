try {
    if (localStorage.getItem('hs-adm:sidebar') === 'colapsada') {
        document.documentElement.classList.add('sidebar-collapsed');
    }
} catch (e) { /* localStorage indisponível: barra lateral expandida */ }
