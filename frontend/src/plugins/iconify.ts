import { addAPIProvider, addCollection, _api } from '@iconify/vue';
import { offlineIcons } from '@/assets/iconify-offline';

/** Setup the iconify offline */
export function setupIconifyOffline() {
  offlineIcons.forEach(collection => addCollection(collection));

  const { VITE_ICONIFY_URL } = import.meta.env;

  if (VITE_ICONIFY_URL) {
    addAPIProvider('', { resources: [VITE_ICONIFY_URL] });
    return;
  }

  // Offline by default: an icon that is not in the generated bundle must never reach the public API.
  _api.setFetch((() => Promise.resolve(new Response('', { status: 404 }))) as typeof fetch);
}
