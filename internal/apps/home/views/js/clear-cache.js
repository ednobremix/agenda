window.clearCache = async function() {
  if (!confirm('Deseja limpar o cache e os dados locais? Isso fará você sair das sessões.')) return;

  try {
    const responses = await Promise.all([
      fetch('/agenda/api/logout', { method: 'POST', cache: 'no-store' }),
      fetch('/terreira/api/member/logout', { method: 'POST', cache: 'no-store' })
    ]);
    if (!responses[0].ok || (!responses[1].ok && responses[1].status !== 401)) {
      throw new Error('Não foi possível encerrar as sessões.');
    }
    localStorage.clear();
    sessionStorage.clear();
    if ('serviceWorker' in navigator) {
      const registrations = await navigator.serviceWorker.getRegistrations();
      const results = await Promise.all(registrations.map(registration => registration.unregister()));
      if (results.some(result => !result)) throw new Error('Não foi possível desregistrar o service worker.');
    }
    if ('caches' in window) {
      const names = await caches.keys();
      await Promise.all(names.map(name => caches.delete(name)));
    }
    window.location.reload();
  } catch (error) {
    console.error('Erro ao limpar cache:', error);
    alert('Não foi possível concluir a limpeza. Verifique a conexão e tente novamente.');
  }
};