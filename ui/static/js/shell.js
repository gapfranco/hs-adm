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

document.addEventListener('click', function (e) {
    document.querySelectorAll('.nav-profile[open]').forEach(function (el) {
        if (!el.contains(e.target)) {
            el.removeAttribute('open');
        }
    });

    const mobile = e.target.closest('[data-mobile-menu]');
    if (mobile) {
        const mode = mobile.getAttribute('data-mobile-menu');
        toggleMobileMenu(mode === 'open' ? true : mode === 'close' ? false : undefined);
    }
});

document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape') {
        document.querySelectorAll('.nav-profile[open]').forEach(function (perfil) {
            perfil.removeAttribute('open');
            if (perfil.contains(e.target)) perfil.querySelector('summary').focus();
        });
        toggleMobileMenu(false);
    }
});
