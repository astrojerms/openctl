<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { get } from 'svelte/store';
  import { UnauthorizedError } from '../lib/api';
  import { auth } from '../lib/auth';
  import { provisioning, type SSHAccess, type SSHAccessReview, type SSHIdentity } from '../lib/provisioning';

  export let vmName: string;
  export let mode: 'prepare' | 'verify' = 'prepare';
  export let onprepared: ((access: SSHAccess) => void) | undefined = undefined;
  export let prepared: SSHAccess | null = null;
  export let publicKey = '';
  export let privateKeyFile = '';
  export let knownHostsFile = '';

  let identities: SSHIdentity[] = [];
  let accesses: SSHAccess[] = [];
  let selectedIdentity = '';
  let selectedAccess = '';
  let identityName = '';
  let access: SSHAccess | null = null;
  let review: SSHAccessReview | null = null;
  let confirmed = false;
  let loading = false;
  let busy = '';
  let error = '';
  let status = '';
  let alive = true;
  let mounted = false;
  let revision = 0;
  let authority = '';
  let context = '';
  let controller = new AbortController();
  $: isAdmin = $auth.kind === 'signed-in' && (!$auth.me.role || $auth.me.role === 'admin');
  $: identity = identities.find((item) => item.name === selectedIdentity);
  $: matchingAccesses = accesses.filter((item) => item.vmName === vmName);
  $: synchronize(vmName, mode, knownHostsFile, privateKeyFile, prepared?.id ?? '');

  function contextKey(name: string, view: string, hosts: string, key: string, id: string) { return JSON.stringify([name, view, hosts, key, id]); }
  function invalidate() {
    revision++;
    controller.abort();
    controller = new AbortController();
    busy = '';
    loading = false;
    review = null;
    confirmed = false;
    error = '';
    status = '';
  }
  function synchronize(name: string, view: string, hosts: string, key: string, id: string) {
    const next = contextKey(name, view, hosts, key, id);
    if (next === context) return;
    if (prepared && prepared.vmName !== name) {
      prepared = null;
      publicKey = '';
      privateKeyFile = '';
      knownHostsFile = '';
    } else if (prepared && (!hosts || hosts === prepared.knownHostsFile) && (!key || key === prepared.privateKeyFile)) {
      publicKey = prepared.publicKey;
      privateKeyFile = prepared.privateKeyFile;
      knownHostsFile = prepared.knownHostsFile;
    }
    context = contextKey(name, view, knownHostsFile, privateKeyFile, prepared?.id ?? '');
    invalidate();
    access = null;
    accesses = [];
    selectedAccess = '';
    if (mounted) void load();
  }
  function canAdminister() {
    const state = get(auth);
    return alive && state.kind === 'signed-in' && (!state.me.role || state.me.role === 'admin');
  }
  const unsubscribe = auth.subscribe((state) => {
    const next = state.kind === 'signed-in' ? JSON.stringify([state.me.principalId, state.me.sessionId, state.me.role]) : state.kind;
    if (next === authority) return;
    authority = next;
    invalidate();
    identities = [];
    accesses = [];
    access = null;
    selectedIdentity = '';
    selectedAccess = '';
    identityName = '';
    if (mounted && state.kind === 'signed-in') void load();
  });
  function unauthorized(cause: unknown) {
    if (!(cause instanceof UnauthorizedError)) return false;
    auth.set({ kind: 'signed-out' });
    return true;
  }
  function findBoundAccess() {
    if (!knownHostsFile) return null;
    const matches = accesses.filter((item) => item.vmName === vmName && item.knownHostsFile === knownHostsFile && (!privateKeyFile || item.privateKeyFile === privateKeyFile));
    return matches.length === 1 ? matches[0] : null;
  }
  async function load() {
    if (!alive || get(auth).kind !== 'signed-in') return;
    invalidate();
    const current = revision;
    loading = true;
    try {
      const [identityResponse, accessResponse] = await Promise.all([
        provisioning.identities({ signal: controller.signal }), provisioning.access({ signal: controller.signal }, vmName),
      ]);
      if (!alive || current !== revision) return;
      identities = identityResponse.identities ?? [];
      accesses = accessResponse.access ?? [];
      if (!identities.some((item) => item.name === selectedIdentity)) selectedIdentity = '';
      access = findBoundAccess();
      if (access) selectedAccess = access.id;
    } catch (cause) {
      if (!alive || current !== revision || unauthorized(cause)) return;
      error = 'Managed SSH records are unavailable. Reload records to try again.';
    } finally {
      if (alive && current === revision) loading = false;
    }
  }
  function accept(value: SSHAccess) {
    if (value.vmName !== vmName) return;
    access = value;
    prepared = value;
    publicKey = value.publicKey;
    privateKeyFile = value.privateKeyFile;
    knownHostsFile = value.knownHostsFile;
    context = contextKey(vmName, mode, knownHostsFile, privateKeyFile, prepared.id);
    selectedAccess = value.id;
    accesses = [...accesses.filter((item) => item.id !== value.id), value];
    review = null;
    confirmed = false;
    onprepared?.(value);
  }
  async function createIdentity() {
    if (!canAdminister() || busy || loading || mode !== 'prepare') return;
    if (!identityName.trim()) { error = 'Enter a unique identity name.'; return; }
    const name = identityName.trim();
    const current = revision;
    busy = 'identity'; error = ''; status = '';
    try {
      const result = await provisioning.createIdentity(name, { signal: controller.signal });
      if (!alive || current !== revision || !canAdminister()) return;
      identities = [...identities, result.identity];
      selectedIdentity = result.identity.name;
      identityName = '';
      status = 'Identity created on the controller. No key was installed on any host.';
    } catch (cause) {
      if (!alive || current !== revision || unauthorized(cause)) return;
      error = 'Identity creation was not confirmed. Reload records before trying again; identities are never overwritten.';
    } finally { if (alive && current === revision) busy = ''; }
  }
  async function prepareAccess() {
    if (!canAdminister() || busy || loading || mode !== 'prepare') return;
    if (!vmName.trim() || !identities.some((item) => item.name === selectedIdentity)) { error = 'Choose an identity and enter the intended VM name first.'; return; }
    const current = revision;
    const name = vmName;
    const identity = selectedIdentity;
    busy = 'prepare'; error = ''; status = '';
    try {
      const result = await provisioning.createAccess(identity, name, { signal: controller.signal });
      if (!alive || current !== revision || !canAdminister()) return;
      accept(result.access);
      status = 'Access intent prepared. Its known_hosts path is reserved, not trusted or ready. No VM was created or changed.';
    } catch (cause) {
      if (!alive || current !== revision || unauthorized(cause)) return;
      error = 'Access preparation was not confirmed. Reload records before creating another intent.';
    } finally { if (alive && current === revision) busy = ''; }
  }
  function useSaved() {
    if (!canAdminister() || busy || loading || mode !== 'prepare') return;
    const value = accesses.find((item) => item.id === selectedAccess && item.vmName === vmName);
    if (!value) return;
    accept(value);
    status = 'Saved access intent selected. Its state is saved metadata, not a fresh readiness check.';
  }
  async function inspect() {
    if (!canAdminister() || busy || loading || mode !== 'verify' || !access) return;
    const target = access;
    const current = revision;
    review = null; confirmed = false; busy = 'review'; error = ''; status = '';
    try {
      const result = await provisioning.reviewAccess(target.id, { signal: controller.signal });
      if (!alive || current !== revision || !canAdminister()) return;
      if (result.access.id !== target.id || result.access.vmName !== vmName || result.access.knownHostsFile !== knownHostsFile || !result.vmIdentity || !result.keyFingerprint || !result.ip) {
        error = 'The review did not match this access intent. Reload records; do not accept another target.';
        return;
      }
      review = result;
    } catch (cause) {
      if (!alive || current !== revision || unauthorized(cause)) return;
      error = 'Guest host-key review is unavailable. Ensure the intended managed VM exists and its guest agent is available, then explicitly review again.';
    } finally { if (alive && current === revision) busy = ''; }
  }
  async function verify() {
    if (!canAdminister() || busy || loading || mode !== 'verify' || !access || !review || !confirmed) return;
    const current = revision;
    const inspected = review;
    busy = 'verify'; error = ''; status = '';
    try {
      const result = await provisioning.verifyAccess(access.id, inspected.vmIdentity, inspected.ip, inspected.keyFingerprint, { signal: controller.signal });
      if (!alive || current !== revision || !canAdminister()) return;
      if (result.access.id !== inspected.access.id || result.access.vmName !== vmName || result.access.knownHostsFile !== knownHostsFile || result.access.state !== 'verified') {
        review = null; confirmed = false;
        error = 'Verification did not return this verified access binding. Reload records before proceeding.';
        return;
      }
      accept(result.access);
      status = 'Guest host-key binding saved after a fresh identity and fingerprint check. This is not a continuing readiness guarantee.';
    } catch (cause) {
      if (!alive || current !== revision || unauthorized(cause)) return;
      review = null; confirmed = false;
      error = 'Host-key verification was not confirmed. Reload saved records, then explicitly review again. A changed guest requires a new access intent.';
    } finally { if (alive && current === revision) busy = ''; }
  }
  function cancel() {
    const submitted = !!busy;
    invalidate();
    if (submitted) status = 'Request canceled locally. A submitted operation may still have completed; reload records before retrying.';
  }
  onMount(() => { mounted = true; void load(); });
  onDestroy(() => { alive = false; mounted = false; unsubscribe(); invalidate(); });
</script>

<section aria-label={mode === 'prepare' ? 'Prepare managed SSH access' : 'Verify managed SSH access'}>
  <h4>{mode === 'prepare' ? 'Prepare managed SSH access before provisioning' : 'Review and verify guest host keys after provisioning'}</h4>
  <p>Intended VM: <strong>{vmName || 'Enter a VM name first'}</strong></p>
  {#if !isAdmin}<p>Creating identities, preparing access and verifying guest trust require an admin role.</p>{/if}
  <button type="button" on:click={load} disabled={loading || !!busy}>Reload managed SSH records</button>
  {#if loading}<p>Loading managed SSH records…</p>{/if}
  {#if error}<p role="alert" class="error">{error}</p>{/if}
  {#if status}<p role="status">{status}</p>{/if}
  {#if mode === 'prepare'}
    <fieldset disabled={!isAdmin || loading || !!busy}>
      <legend>Controller-managed Ed25519 identity</legend>
      <label>Existing identity<select aria-label="Managed SSH identity" bind:value={selectedIdentity}><option value="">Choose an identity</option>{#each identities as item}<option value={item.name}>{item.name}</option>{/each}</select></label>
      <label>New identity name<input aria-label="New SSH identity name" bind:value={identityName} autocomplete="off" /></label>
      <button type="button" on:click={createIdentity}>Create managed identity</button>
      <p>Private keys stay on the controller in private files. This console never requests or displays private key bytes.</p>
      {#if identity}<label>Identity public key<textarea aria-label="Identity public key" readonly value={identity.publicKey}></textarea></label>{/if}
      <button type="button" on:click={prepareAccess} disabled={!selectedIdentity || !vmName.trim()}>Prepare access for this VM</button>
      {#if matchingAccesses.length}
        <label>Saved intent for this VM<select aria-label="Saved SSH access intent" bind:value={selectedAccess}><option value="">Choose an exact saved intent</option>{#each matchingAccesses as item}<option value={item.id}>{item.identityName} — {item.id} ({item.state})</option>{/each}</select></label>
        <button type="button" on:click={useSaved} disabled={!selectedAccess}>Use saved access intent</button>
      {/if}
    </fieldset>
    <p>Authorize the displayed public key through your independently trusted image/bootstrap or out-of-band administration before SSH is needed. Preparing access does not install authorized_keys, provision a VM, contact a guest, or trust any host key.</p>
  {:else}
    <p>Review uses native Proxmox guest-agent inspection of the managed VM, not a network keyscan. No host key is accepted automatically. Compare the immutable identity, IP and fingerprint with your intended guest before explicitly verifying.</p>
    {#if !loading && !access}<p>No unique saved access intent matches this VM and the exact known_hosts path. Prepare access first, or select its original paths; a different intent is never selected automatically.</p>{/if}
  {/if}
  {#if access}
    <p>Access intent <code>{access.id}</code> — saved state: <strong>{access.state}</strong>. Saved state is not a fresh guest readiness check.</p>
    <label>Access public key<textarea aria-label="Access public key" readonly value={access.publicKey}></textarea></label>
    <p>Controller identity file: <code>{access.privateKeyFile}</code><br />Reserved known_hosts file: <code>{access.knownHostsFile}</code></p>
    {#if access.state !== 'verified'}<p>The reserved known_hosts path is not trusted until explicit guest review and verification after the VM exists.</p>{/if}
    {#if mode === 'verify'}
      <button type="button" on:click={inspect} disabled={!isAdmin || loading || !!busy}>Review guest host key</button>
      {#if review}
        <dl><dt>Immutable VM identity</dt><dd>{review.vmIdentity}</dd><dt>Guest IP</dt><dd>{review.ip}</dd><dt>SSH host-key fingerprint</dt><dd>{review.keyFingerprint}</dd></dl>
        <label class="check"><input type="checkbox" aria-label="Confirm reviewed guest identity and fingerprint" bind:checked={confirmed} disabled={!isAdmin || !!busy} />I reviewed this exact guest identity, IP and SSH fingerprint and authorize saving this host-key binding.</label>
        <button type="button" on:click={verify} disabled={!isAdmin || !confirmed || !!busy}>Verify and save guest host key</button>
      {/if}
    {/if}
  {/if}
  {#if busy}<button type="button" on:click={cancel}>Cancel local SSH request</button>{/if}
</section>

<style>
  section { grid-column: 1 / -1; margin-block: 1rem; padding: 1rem; border: 1px solid #7775; border-radius: 6px; }
  fieldset { display: grid; gap: 0.7rem; margin-block: 1rem; }
  label { display: grid; gap: 0.3rem; margin-block: 0.6rem; }
  textarea, input, select { background: var(--bg, #16191e); color: inherit; border: 1px solid #7778; border-radius: 4px; padding: 0.4rem; min-width: 0; }
  textarea { min-height: 5rem; font-family: monospace; }
  .check { display: flex; align-items: baseline; }
  code, dd { overflow-wrap: anywhere; }
  .error { color: var(--danger, #f87171); }
  @media (prefers-color-scheme: light) {
    textarea, input, select { background: #fff; border-color: #ccc; }
  }
</style>
