import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mount, tick, unmount } from 'svelte';
import { get } from 'svelte/store';
import Consumer from './ManagedAccess.test.svelte';
import { UnauthorizedError } from '../lib/api';
import { auth } from '../lib/auth';
import { provisioning, type SSHAccess, type SSHAccessReview, type SSHIdentity } from '../lib/provisioning';

const identity: SSHIdentity = { name: 'bootstrap', publicKey: 'ssh-ed25519 PUBLIC identity', privateKeyFile: '/controller/ssh/bootstrap' };
const access: SSHAccess = {
  id: 'access-one', vmName: 'media', identityName: identity.name, publicKey: identity.publicKey,
  privateKeyFile: identity.privateKeyFile, knownHostsFile: '/controller/ssh/access-one.known_hosts', state: 'unverified',
};
const reviewed: SSHAccessReview = { access, vmIdentity: 'proxmox/lab/pve1/101', ip: '192.0.2.10', keyFingerprint: 'SHA256:guest-public-key' };
const verified: SSHAccess = { ...access, state: 'verified', vmIdentity: reviewed.vmIdentity, ip: reviewed.ip, keyFingerprint: reviewed.keyFingerprint };
let host: HTMLDivElement;
let component: Record<string, unknown> | undefined;
const onprepared = vi.fn();
beforeEach(() => {
  host = document.createElement('div'); document.body.append(host);
  auth.set({ kind: 'signed-in', me: { userId: 'operator', principalId: 'operator', sessionId: 'session', role: 'admin' } });
  onprepared.mockReset();
  vi.spyOn(provisioning, 'identities').mockResolvedValue({ identities: [identity] });
  vi.spyOn(provisioning, 'createIdentity').mockResolvedValue({ identity: { ...identity, name: 'new-key' } });
  vi.spyOn(provisioning, 'access').mockResolvedValue({ access: [access] });
  vi.spyOn(provisioning, 'createAccess').mockResolvedValue({ access });
  vi.spyOn(provisioning, 'reviewAccess').mockResolvedValue(reviewed);
  vi.spyOn(provisioning, 'verifyAccess').mockResolvedValue({ access: verified });
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('Unexpected HTTP in managed access consumer test')));
});
afterEach(async () => {
  if (component) await unmount(component); component = undefined;
  host.remove(); auth.set({ kind: 'unknown' }); vi.restoreAllMocks(); vi.unstubAllGlobals();
});
async function settle() { for (let i = 0; i < 8; i++) { await Promise.resolve(); await tick(); } }
function button(label: string) {
  const result = [...host.querySelectorAll<HTMLButtonElement>('button')].find((node) => node.textContent?.trim() === label);
  if (!result) throw new Error(`Missing control ${label}`); return result;
}
function input(label: string, value: string) {
  const node = host.querySelector<HTMLInputElement>(`[aria-label="${label}"]`)!;
  node.value = value; node.dispatchEvent(new Event('input', { bubbles: true }));
}
async function select(label: string, value: string) {
  const node = host.querySelector<HTMLSelectElement>(`[aria-label="${label}"]`)!;
  node.value = value; node.dispatchEvent(new Event('change', { bubbles: true })); await settle();
}
function confirm() {
  const node = host.querySelector<HTMLInputElement>('[aria-label="Confirm reviewed guest identity and fingerprint"]')!;
  node.checked = true; node.dispatchEvent(new Event('change', { bubbles: true }));
}
async function open(mode: 'prepare' | 'verify' = 'prepare', knownHostsFile = '') {
  component = mount(Consumer, { target: host, props: { mode, knownHostsFile, onprepared } }); await settle();
}

describe('managed SSH access consumer', () => {
  it('prepares stable controller paths before provisioning, exposes only the public key, and never reviews or verifies automatically', async () => {
    await open(); await select('Managed SSH identity', identity.name);
    expect(host.querySelector<HTMLTextAreaElement>('[aria-label="Identity public key"]')!.value).toBe(identity.publicKey);
    button('Prepare access for this VM').click(); await settle();
    expect(provisioning.createAccess).toHaveBeenCalledWith(identity.name, 'media', expect.objectContaining({ signal: expect.any(AbortSignal) }));
    expect(onprepared).toHaveBeenCalledWith(access);
    expect(host.querySelector<HTMLInputElement>('[aria-label="Consumer known_hosts path"]')!.value).toBe(access.knownHostsFile);
    expect(host.querySelector('[aria-label="Consumer private key path"]')?.textContent).toBe(access.privateKeyFile);
    expect(host.querySelector('[aria-label="Consumer public key"]')?.textContent).toBe(identity.publicKey);
    expect(host.textContent).toContain('does not install authorized_keys');
    expect(host.textContent).toContain('reserved, not trusted or ready');
    expect(provisioning.reviewAccess).not.toHaveBeenCalled(); expect(provisioning.verifyAccess).not.toHaveBeenCalled();
  });

  it('creates a named server identity only on explicit action', async () => {
    await open(); input('New SSH identity name', 'new-key');
    expect(provisioning.createIdentity).not.toHaveBeenCalled();
    button('Create managed identity').click(); await settle();
    expect(provisioning.createIdentity).toHaveBeenCalledWith('new-key', expect.objectContaining({ signal: expect.any(AbortSignal) }));
    expect(host.querySelector<HTMLSelectElement>('[aria-label="Managed SSH identity"]')!.value).toBe('new-key');
    expect(host.textContent).toContain('No key was installed');
    expect(provisioning.createAccess).not.toHaveBeenCalled();
  });

  it('reuses only an explicitly chosen saved intent for the intended VM', async () => {
    vi.mocked(provisioning.access).mockResolvedValue({ access: [access, { ...access, id: 'other-vm', vmName: 'database' }] });
    await open();
    expect(onprepared).not.toHaveBeenCalled();
    expect(host.querySelector('[aria-label="Saved SSH access intent"]')?.textContent).not.toContain('other-vm');
    await select('Saved SSH access intent', access.id); button('Use saved access intent').click(); await settle();
    expect(onprepared).toHaveBeenCalledWith(access); expect(provisioning.createAccess).not.toHaveBeenCalled();
  });

  it('restores the exact known_hosts binding after reload and requires review plus explicit fingerprint consent', async () => {
    vi.mocked(provisioning.access).mockResolvedValue({ access: [{ ...access, id: 'wrong', knownHostsFile: '/controller/other-hosts' }, access] });
    await open('verify', access.knownHostsFile);
    expect(provisioning.reviewAccess).not.toHaveBeenCalled();
    button('Review guest host key').click(); await settle();
    expect(provisioning.reviewAccess).toHaveBeenCalledWith(access.id, expect.objectContaining({ signal: expect.any(AbortSignal) }));
    expect(host.textContent).toContain(reviewed.vmIdentity); expect(host.textContent).toContain(reviewed.ip); expect(host.textContent).toContain(reviewed.keyFingerprint);
    expect(button('Verify and save guest host key').disabled).toBe(true);
    confirm(); await tick(); button('Verify and save guest host key').click(); await settle();
    expect(provisioning.verifyAccess).toHaveBeenCalledWith(access.id, reviewed.vmIdentity, reviewed.ip, reviewed.keyFingerprint, expect.objectContaining({ signal: expect.any(AbortSignal) }));
    expect(onprepared).toHaveBeenCalledWith(verified);
    expect(host.textContent).toContain('not a continuing readiness guarantee');
  });

  it('accepts an optional prepared record as bound paths without treating it as current guest readiness', async () => {
    component = mount(Consumer, { target: host, props: { mode: 'verify', prepared: access, onprepared } }); await settle();
    expect(host.querySelector<HTMLInputElement>('[aria-label="Consumer known_hosts path"]')!.value).toBe(access.knownHostsFile);
    expect(host.textContent).toContain('saved state: unverified');
    expect(provisioning.reviewAccess).not.toHaveBeenCalled();
    expect(onprepared).not.toHaveBeenCalled();
  });

  it.each(['', '/controller/not-this-intent'])('never chooses a different intent for unmatched path %s', async (path) => {
    await open('verify', path);
    expect(host.textContent).toContain('No unique saved access intent matches');
    expect(host.textContent).not.toContain('Review guest host key');
    expect(provisioning.reviewAccess).not.toHaveBeenCalled();
  });

  it('does not report saved verified metadata as fresh readiness or repeat verification on reload', async () => {
    vi.mocked(provisioning.access).mockResolvedValue({ access: [verified] });
    await open('verify', access.knownHostsFile);
    expect(host.textContent).toContain('saved state: verified');
    expect(host.textContent).toContain('not a fresh guest readiness check');
    expect(provisioning.reviewAccess).not.toHaveBeenCalled(); expect(provisioning.verifyAccess).not.toHaveBeenCalled();
  });

  it('discards a pending preparation when the intended VM changes', async () => {
    const pending = Promise.withResolvers<{ access: SSHAccess }>();
    vi.mocked(provisioning.createAccess).mockReturnValueOnce(pending.promise);
    await open(); await select('Managed SSH identity', identity.name); button('Prepare access for this VM').click(); await tick();
    const signal = vi.mocked(provisioning.createAccess).mock.calls[0][2]?.signal;
    input('Consumer VM name', 'database'); await settle();
    expect(signal?.aborted).toBe(true);
    pending.resolve({ access }); await settle();
    expect(onprepared).not.toHaveBeenCalled();
    expect(host.querySelector<HTMLInputElement>('[aria-label="Consumer known_hosts path"]')!.value).toBe('');
  });

  it('clears prepared paths when changing the intended VM rather than reusing another guest binding', async () => {
    await open(); await select('Managed SSH identity', identity.name); button('Prepare access for this VM').click(); await settle();
    input('Consumer VM name', 'database'); await settle();
    expect(host.querySelector<HTMLInputElement>('[aria-label="Consumer known_hosts path"]')!.value).toBe('');
    expect(host.querySelector('[aria-label="Consumer private key path"]')?.textContent).toBe('');
    expect(host.textContent).not.toContain('Access intent access-one');
  });

  it('invalidates pending guest review when the selected exact path changes', async () => {
    const pending = Promise.withResolvers<SSHAccessReview>(); vi.mocked(provisioning.reviewAccess).mockReturnValueOnce(pending.promise);
    await open('verify', access.knownHostsFile); button('Review guest host key').click(); await tick();
    const signal = vi.mocked(provisioning.reviewAccess).mock.calls[0][1]?.signal;
    input('Consumer known_hosts path', '/controller/different-intent'); await settle();
    pending.resolve(reviewed); await settle();
    expect(signal?.aborted).toBe(true);
    expect(host.textContent).not.toContain(reviewed.keyFingerprint);
    expect(provisioning.verifyAccess).not.toHaveBeenCalled();
  });

  it('invalidates explicit review and ignores a pending verify after authority changes', async () => {
    const pending = Promise.withResolvers<{ access: SSHAccess }>(); vi.mocked(provisioning.verifyAccess).mockReturnValueOnce(pending.promise);
    await open('verify', access.knownHostsFile); button('Review guest host key').click(); await settle();
    confirm(); await tick(); button('Verify and save guest host key').click(); await tick();
    const signal = vi.mocked(provisioning.verifyAccess).mock.calls[0][4]?.signal;
    auth.set({ kind: 'signed-in', me: { userId: 'other', principalId: 'other', sessionId: 'other-session', role: 'admin' } }); await settle();
    pending.resolve({ access: verified }); await settle();
    expect(signal?.aborted).toBe(true); expect(onprepared).not.toHaveBeenCalled();
    expect(host.querySelector('[aria-label="Confirm reviewed guest identity and fingerprint"]')).toBeNull();
    expect(host.textContent).not.toContain('binding saved after');
  });

  it('aborts local cancellation and teardown without treating a late response as success', async () => {
    const pending = Promise.withResolvers<{ access: SSHAccess }>(); vi.mocked(provisioning.createAccess).mockReturnValueOnce(pending.promise);
    await open(); await select('Managed SSH identity', identity.name); button('Prepare access for this VM').click(); await tick();
    button('Cancel local SSH request').click(); await tick();
    expect(vi.mocked(provisioning.createAccess).mock.calls[0][2]?.signal?.aborted).toBe(true);
    expect(host.textContent).toContain('may still have completed');
    await unmount(component!); component = undefined; pending.resolve({ access }); await settle();
    expect(onprepared).not.toHaveBeenCalled(); expect(host.textContent).toBe('');
  });

  it('clears review consent after a failed verification and never exposes raw provider diagnostics', async () => {
    vi.mocked(provisioning.verifyAccess).mockRejectedValueOnce(new Error('private provider diagnostics'));
    await open('verify', access.knownHostsFile); button('Review guest host key').click(); await settle();
    confirm(); await tick(); button('Verify and save guest host key').click(); await settle();
    expect(host.textContent).toContain('Host-key verification was not confirmed');
    expect(host.textContent).not.toContain('private provider diagnostics');
    expect(host.querySelector('[aria-label="Confirm reviewed guest identity and fingerprint"]')).toBeNull();
  });

  it('does not mutate from a stale admin control after role loss', async () => {
    await open(); await select('Managed SSH identity', identity.name); const prepare = button('Prepare access for this VM');
    auth.set({ kind: 'signed-in', me: { userId: 'reader', principalId: 'reader', sessionId: 'reader-session', role: 'viewer' } });
    prepare.click(); await settle(); expect(provisioning.createAccess).not.toHaveBeenCalled();
    expect(button('Create managed identity').matches(':disabled')).toBe(true);
  });

  it('ends an expired session without displaying server response bodies', async () => {
    vi.mocked(provisioning.createIdentity).mockRejectedValueOnce(new UnauthorizedError('sensitive session error'));
    await open(); input('New SSH identity name', 'new-key'); button('Create managed identity').click(); await settle();
    expect(get(auth).kind).toBe('signed-out'); expect(host.textContent).not.toContain('sensitive session error');
  });
});
