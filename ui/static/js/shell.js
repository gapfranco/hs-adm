function toggleMobileMenu(open) {
    const panel = document.getElementById('mobile-menu');
    const btn = document.getElementById('mobile-menu-btn');
    if (!panel) return;
    const wasOpen = !panel.classList.contains('hidden');
    const shouldOpen = open !== undefined ? open : panel.classList.contains('hidden');
    if (wasOpen === shouldOpen) return;
    panel.classList.toggle('hidden', !shouldOpen);
    panel.setAttribute('aria-hidden', shouldOpen ? 'false' : 'true');
    if (btn) btn.setAttribute('aria-expanded', shouldOpen ? 'true' : 'false');
    document.body.classList.toggle('overflow-hidden', shouldOpen);
    if (shouldOpen) panel.querySelector('button[data-mobile-menu="close"]')?.focus();
    else btn?.focus();
}

const chaveSidebar = 'hs-adm:sidebar';

function atualizarBotaoSidebar() {
    const btn = document.querySelector('[data-sidebar-toggle]');
    if (!btn) return;
    const colapsada = document.documentElement.classList.contains('sidebar-collapsed');
    const rotulo = colapsada ? 'Expandir menu lateral' : 'Recolher menu lateral';
    btn.setAttribute('aria-expanded', colapsada ? 'false' : 'true');
    btn.setAttribute('aria-label', rotulo);
    btn.setAttribute('title', rotulo);
}

function alternarSidebar() {
    const colapsada = document.documentElement.classList.toggle('sidebar-collapsed');
    try {
        localStorage.setItem(chaveSidebar, colapsada ? 'colapsada' : 'expandida');
    } catch (e) { /* sem persistência */ }
    atualizarBotaoSidebar();
}

atualizarBotaoSidebar();

document.addEventListener('click', function (e) {
    if (e.target.closest('[data-sidebar-toggle]')) alternarSidebar();

    const mobile = e.target.closest('[data-mobile-menu]');
    if (mobile) {
        const mode = mobile.getAttribute('data-mobile-menu');
        toggleMobileMenu(mode === 'open' ? true : mode === 'close' ? false : undefined);
    }
});

document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape') {
        toggleMobileMenu(false);
    }
});
