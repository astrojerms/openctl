import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mount, tick, unmount } from 'svelte';
import { get } from 'svelte/store';
import Providers from './Providers.svelte';
import { providersApi, UnauthorizedError } from '../lib/api';
import { provisioning, type ProxmoxContextConfig } from '../lib/provisioning';
import { auth } from '../lib/auth';

const context: ProxmoxContextConfig = {
  name: 'lab', endpoint: 'https://saved.example:8006', node: 'pve1', tokenId: 'root@pam!lab',
  hasSecret: true, tokenSecretFile: '/controller/token', caFile: '/controller/trusted.pem', defaultContext: true,
  snippetSsh: { hosts: { pve1: 'ssh.example' }, user: 'bootstrap', identityFile: '/controller/snippet-key', knownHostsFile: '/controller/snippet-hosts' },
};
const other = { name: 'dns', endpoint: 'https://dns.example', tokenId: 'dns-token', hasSecret: true, caFile: '/controller/dns-ca.pem', insecureSkipVerify: false };
let component: Record<string, unknown> | undefined;
let host: HTMLDivElement;
beforeEach(() => {
  host = document.createElement('div'); document.body.append(host);
  auth.set({ kind: 'signed-in', me: { userId: 'operator', sessionId: 'session', principalId: 'operator', role: 'admin' } });
  vi.spyOn(providersApi, 'list').mockResolvedValue({ providers: [{ name: 'proxmox', endpoint: 'https://old-flat.example' }, other] });
  vi.spyOn(providersApi, 'upsert').mockResolvedValue({ provider: other });
  vi.spyOn(providersApi, 'delete').mockRejectedValue(new Error('Unexpected delete'));
  vi.spyOn(provisioning, 'contexts').mockResolvedValue({
    contexts: [context], activeContexts: [{ name: 'lab', endpoint: 'https://active.example:8006', defaultContext: true }], restartRequired: true,
  });
  vi.spyOn(provisioning, 'saveContext').mockResolvedValue({ context, restartRequired: true, message: 'Untrusted server message' });
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('Unexpected HTTP in isolated consumer test')));
});
afterEach(async () => {
  if (component) await unmount(component); component = undefined;
  host.remove(); auth.set({ kind: 'unknown' }); vi.restoreAllMocks(); vi.unstubAllGlobals();
});
async function settle() { for (let i = 0; i < 8; i++) { await Promise.resolve(); await tick(); } }
function button(label: string) {
  const found = [...host.querySelectorAll<HTMLButtonElement>('button')].find((node) => node.textContent?.trim() === label);
  if (!found) throw new Error(`Missing control ${label}`); return found;
}
function input(selector: string, value: string) {
  const node = host.querySelector<HTMLInputElement | HTMLTextAreaElement>(selector)!;
  node.value = value; node.dispatchEvent(new Event('input', { bubbles: true }));
}
async function select(selector: string, value: string) {
  const node = host.querySelector<HTMLSelectElement>(selector)!;
  node.value = value; node.dispatchEvent(new Event('change', { bubbles: true })); await tick();
}
function check(selector: string) {
  const node = host.querySelector<HTMLInputElement>(selector)!; node.checked = true; node.dispatchEvent(new Event('change', { bubbles: true }));
}
async function open() {
  component = mount(Providers, { target: host }); await settle();
  button('Edit context lab').click(); await tick();
}

describe('named Proxmox setup consumer', () => {
  it('separates saved and startup authority, replacing only the old Proxmox editor', async () => {
    await open();
    expect(host.textContent).toContain('https://saved.example:8006');
    expect(host.textContent).toContain('https://active.example:8006');
    expect(host.textContent).not.toContain('https://old-flat.example');
    expect(host.querySelector('#prov-insecure')).toBeNull();
    expect(host.querySelector<HTMLInputElement>('#pve-context-name')!.disabled).toBe(true);
    expect(host.querySelector('#pve-token-secret')).toBeNull();
    input('#pve-ca-file', '/controller/rotated.pem');
    button('Save context').click(); await settle();
    expect(provisioning.saveContext).toHaveBeenCalledWith(expect.objectContaining({
      name: 'lab', endpoint: context.endpoint, node: 'pve1', tokenId: context.tokenId, tokenSecret: '', tokenSecretFile: '',
      caFile: '/controller/rotated.pem', caPem: '', setDefault: false, snippetSsh: context.snippetSsh,
    }), expect.objectContaining({ signal: expect.any(AbortSignal) }));
    expect(providersApi.upsert).not.toHaveBeenCalled();
    expect(host.textContent).toContain('Restart the controller explicitly');
    expect(host.textContent).not.toContain('Untrusted server message');
  });

  it('supports inline or controller-file credentials, verified public PEM and per-node snippet trust without an insecure bypass', async () => {
    await open();
    await select('#pve-secret-source', 'file'); input('#pve-token-secret-file', '/controller/new-token');
    await select('#pve-ca-source', 'pem'); input('#pve-ca-pem', 'PUBLIC CA PEM');
    await select('#pve-hosts-source', 'paste'); input('#pve-known-hosts', 'ssh.example ssh-ed25519 PUBLIC');
    input('#pve-ssh-user', 'automation'); input('#pve-ssh-identity', '/controller/new-snippet-key');
    button('Add snippet SSH node').click(); await tick();
    input('[aria-label="Snippet node 2"]', 'pve2'); input('[aria-label="Snippet host 2"]', 'ssh2.example');
    button('Save context').click(); await settle();
    expect(provisioning.saveContext).not.toHaveBeenCalled();
    check('#pve-ca-verified'); check('#pve-hosts-verified'); check('#pve-default');
    button('Save context').click(); await settle();
    const request = vi.mocked(provisioning.saveContext).mock.calls[0][0];
    expect(request).toMatchObject({
      tokenSecret: '', tokenSecretFile: '/controller/new-token', caFile: '', caPem: 'PUBLIC CA PEM', setDefault: true,
      snippetSsh: { hosts: { pve1: 'ssh.example', pve2: 'ssh2.example' }, user: 'automation', identityFile: '/controller/new-snippet-key', knownHostsFile: '' },
      knownHosts: 'ssh.example ssh-ed25519 PUBLIC',
    });
    expect(request).not.toHaveProperty('insecureSkipVerify');
  });

  it.each(['http://pve.example:8006', 'https://user:private-password@pve.example', 'https://pve.example?token=private-token'])('blocks unsafe endpoint %s', async (endpoint) => {
    await open(); input('#pve-endpoint', endpoint); button('Save context').click(); await settle();
    expect(provisioning.saveContext).not.toHaveBeenCalled();
    expect(host.querySelector('[role="alert"]')?.textContent).toContain('Use an HTTPS endpoint');
  });

  it('creates a named context with an inline secret and explicit default choice', async () => {
    component = mount(Providers, { target: host }); await settle();
    button('Add Proxmox context').click(); await tick();
    input('#pve-context-name', 'production'); input('#pve-endpoint', 'https://production.example');
    input('#pve-token-id', 'automation@pve!console'); input('#pve-token-secret', 'private-draft-secret');
    button('Save context').click(); await settle();
    expect(vi.mocked(provisioning.saveContext).mock.calls[0][0]).toMatchObject({
      name: 'production', tokenSecret: 'private-draft-secret', tokenSecretFile: '', setDefault: false,
    });
    expect(host.querySelector('#pve-token-secret')).toBeNull();
  });

  it('keeps other provider editing functional and blocks flat Proxmox creation', async () => {
    component = mount(Providers, { target: host }); await settle();
    button('Edit').click(); await tick(); input('#prov-endpoint', 'https://new-dns.example');
    button('Save').click(); await settle();
    expect(providersApi.upsert).toHaveBeenCalledWith(expect.objectContaining({ name: 'dns', endpoint: 'https://new-dns.example', tokenSecret: '', caFile: '/controller/dns-ca.pem', insecureSkipVerify: false }), expect.anything());
    button('+ Add provider').click(); await tick(); input('#prov-name', 'proxmox');
    button('Save').click(); await settle();
    expect(providersApi.upsert).toHaveBeenCalledTimes(1);
    expect(host.textContent).toContain('Use the named Proxmox context setup');
  });

  it('aborts stale writes and clears secret drafts even when another admin takes authority', async () => {
    const pending = Promise.withResolvers<{ context: ProxmoxContextConfig; restartRequired: boolean; message: string }>();
    vi.mocked(provisioning.saveContext).mockReturnValueOnce(pending.promise);
    await open(); await select('#pve-secret-source', 'inline'); input('#pve-token-secret', 'private-draft-secret');
    button('Save context').click(); await tick();
    const signal = vi.mocked(provisioning.saveContext).mock.calls[0][1]?.signal;
    auth.set({ kind: 'signed-in', me: { userId: 'other', sessionId: 'new-session', principalId: 'other', role: 'admin' } }); await settle();
    expect(signal?.aborted).toBe(true); expect(host.querySelector('#pve-token-secret')).toBeNull();
    pending.resolve({ context, restartRequired: true, message: 'private-provider-error' }); await settle();
    expect(host.textContent).not.toContain('Context saved only');
    expect(host.textContent).not.toContain('private-draft-secret');
  });

  it('ignores canceled and unmounted completions without claiming active configuration changed', async () => {
    const pending = Promise.withResolvers<{ context: ProxmoxContextConfig; restartRequired: boolean; message: string }>();
    vi.mocked(provisioning.saveContext).mockReturnValueOnce(pending.promise);
    await open(); button('Save context').click(); await tick();
    button('Cancel local request').click(); await tick();
    expect(vi.mocked(provisioning.saveContext).mock.calls[0][1]?.signal?.aborted).toBe(true);
    expect(host.textContent).toContain('may still have completed');
    await unmount(component!); component = undefined;
    pending.resolve({ context, restartRequired: true, message: 'late' }); await settle();
    expect(host.textContent).toBe('');
  });

  it('shows only static failure diagnostics and clears typed secrets', async () => {
    vi.mocked(provisioning.saveContext).mockRejectedValueOnce(new Error('provider leaked private-draft-secret'));
    await open(); await select('#pve-secret-source', 'inline'); input('#pve-token-secret', 'private-draft-secret');
    button('Save context').click(); await settle();
    expect(host.textContent).toContain('Context could not be saved');
    expect(host.textContent).not.toContain('provider leaked');
    expect(host.querySelector<HTMLInputElement>('#pve-token-secret')!.value).toBe('');
  });

  it('ends the session on authorization loss, removing credential inputs', async () => {
    vi.mocked(provisioning.saveContext).mockRejectedValueOnce(new UnauthorizedError('private provider detail'));
    await open(); button('Save context').click(); await settle();
    expect(get(auth).kind).toBe('signed-out');
    expect(host.querySelector('#pve-context-name')).toBeNull();
    expect(host.textContent).not.toContain('private provider detail');
  });
});
