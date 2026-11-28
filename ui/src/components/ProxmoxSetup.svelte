<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { get } from 'svelte/store';
  import { UnauthorizedError } from '../lib/api';
  import { auth } from '../lib/auth';
  import { provisioning, type ActiveProxmoxContext, type ProxmoxContextConfig, type SaveProxmoxContextRequest } from '../lib/provisioning';

  let contexts: ProxmoxContextConfig[] = [];
  let activeContexts: ActiveProxmoxContext[] = [];
  let restartRequired = false;
  let loading = true;
  let error = '';
  let status = '';
  let editing = false;
  let existing = false;
  let saving = false;
  let form = emptyForm();
  let mounted = false;
  let alive = true;
  let authority = '';
  let revision = 0;
  let loadRevision = 0;
  let loadController = new AbortController();
  let saveController = new AbortController();
  $: isAdmin = $auth.kind === 'signed-in' && (!$auth.me.role || $auth.me.role === 'admin');

  function emptyForm() {
    return {
      name: '', endpoint: '', node: '', tokenId: '', secretMode: 'inline', tokenSecret: '', tokenSecretFile: '',
      caMode: 'system', caFile: '', caPem: '', caVerified: false,
      hosts: [] as { node: string; host: string }[], user: '', identityFile: '', knownHostsMode: 'file', knownHostsFile: '', knownHosts: '', hostsVerified: false,
      setDefault: false,
    };
  }
  function canAdminister() {
    const state = get(auth);
    return alive && state.kind === 'signed-in' && (!state.me.role || state.me.role === 'admin');
  }
  function close() {
    revision++;
    saveController.abort();
    saveController = new AbortController();
    editing = false;
    saving = false;
    form = emptyForm();
    error = '';
  }
  function cancel() {
    const submitted = saving;
    close();
    if (submitted) status = 'Request canceled locally. A submitted save may still have completed; reload saved contexts before retrying.';
  }
  const unsubscribe = auth.subscribe((state) => {
    const next = state.kind === 'signed-in' ? JSON.stringify([state.me.principalId, state.me.sessionId, state.me.role]) : state.kind;
    if (next === authority) return;
    authority = next;
    close();
    loadRevision++;
    loadController.abort();
    loadController = new AbortController();
    contexts = [];
    activeContexts = [];
    restartRequired = false;
    status = '';
    loading = state.kind === 'signed-in';
    if (mounted && state.kind === 'signed-in') void refresh();
  });
  function unauthorized(cause: unknown) {
    if (!(cause instanceof UnauthorizedError)) return false;
    auth.set({ kind: 'signed-out' });
    return true;
  }
  async function refresh() {
    if (!alive || get(auth).kind !== 'signed-in') return;
    const current = ++loadRevision;
    loadController.abort();
    loadController = new AbortController();
    loading = true;
    error = '';
    try {
      const response = await provisioning.contexts({ signal: loadController.signal });
      if (!alive || current !== loadRevision) return;
      contexts = (response.contexts ?? []).slice().sort((a, b) => a.name.localeCompare(b.name));
      activeContexts = response.activeContexts ?? [];
      restartRequired = response.restartRequired ?? false;
    } catch (cause) {
      if (!alive || current !== loadRevision || unauthorized(cause)) return;
      error = 'Saved Proxmox contexts are unavailable. Reload to try again.';
    } finally {
      if (alive && current === loadRevision) loading = false;
    }
  }
  function open(context?: ProxmoxContextConfig) {
    if (!canAdminister() || saving) return;
    close();
    status = '';
    existing = !!context;
    if (context) {
      form = {
        ...emptyForm(), name: context.name, endpoint: context.endpoint, node: context.node ?? '', tokenId: context.tokenId ?? '',
        secretMode: 'preserve', tokenSecretFile: context.tokenSecretFile ?? '',
        caMode: context.caFile ? 'file' : 'system', caFile: context.caFile ?? '',
        hosts: Object.entries(context.snippetSsh?.hosts ?? {}).map(([node, host]) => ({ node, host })),
        user: context.snippetSsh?.user ?? '', identityFile: context.snippetSsh?.identityFile ?? '', knownHostsFile: context.snippetSsh?.knownHostsFile ?? '',
      };
    }
    editing = true;
  }
  async function save() {
    if (!canAdminister() || !editing || saving) return;
    error = '';
    if (!form.name.trim() || !form.tokenId.trim()) { error = 'A context name and token ID are required.'; return; }
    try {
      const endpoint = new URL(form.endpoint);
      if (endpoint.protocol !== 'https:' || !endpoint.hostname || endpoint.username || endpoint.password || endpoint.search || endpoint.hash) throw new Error();
    } catch { error = 'Use an HTTPS endpoint without embedded credentials, query or fragment.'; return; }
    if (form.secretMode === 'inline' && !form.tokenSecret.trim()) { error = 'Enter a token secret or choose another secret source.'; return; }
    if (form.secretMode === 'file' && !form.tokenSecretFile.trim()) { error = 'Enter a controller-host token secret file path.'; return; }
    if (form.caMode === 'file' && !form.caFile.trim()) { error = 'Enter a controller-host CA bundle path.'; return; }
    if (form.caMode === 'pem' && (!form.caPem.trim() || !form.caVerified)) { error = 'Paste the public CA PEM and confirm its independent verification.'; return; }
    if (form.knownHostsMode === 'paste' && (!form.knownHosts.trim() || !form.hostsVerified)) { error = 'Paste public known_hosts entries and confirm their independent verification.'; return; }
    const hosts: Record<string, string> = {};
    for (const row of form.hosts) {
      const node = row.node.trim();
      if (!node || !row.host.trim() || Object.hasOwn(hosts, node)) { error = 'Each snippet SSH mapping needs a unique node and a host.'; return; }
      Object.defineProperty(hosts, node, { value: row.host.trim(), enumerable: true });
    }
    const request: SaveProxmoxContextRequest = {
      name: form.name.trim(), endpoint: form.endpoint.trim(), node: form.node.trim(), tokenId: form.tokenId.trim(),
      tokenSecret: form.secretMode === 'inline' ? form.tokenSecret : '',
      tokenSecretFile: form.secretMode === 'file' ? form.tokenSecretFile.trim() : '',
      caFile: form.caMode === 'file' ? form.caFile.trim() : '', caPem: form.caMode === 'pem' ? form.caPem : '',
      snippetSsh: { hosts, user: form.user.trim(), identityFile: form.identityFile.trim(), knownHostsFile: form.knownHostsMode === 'file' ? form.knownHostsFile.trim() : '' },
      knownHosts: form.knownHostsMode === 'paste' ? form.knownHosts : '', setDefault: form.setDefault,
    };
    const current = revision;
    saving = true;
    try {
      await provisioning.saveContext(request, { signal: saveController.signal });
      if (!alive || current !== revision || !canAdminister()) return;
      close();
      status = 'Context saved only. Restart the controller explicitly to activate these credentials, trust and snippet SSH settings. No connection was tested.';
      await refresh();
    } catch (cause) {
      if (!alive || current !== revision || unauthorized(cause)) return;
      form.tokenSecret = '';
      error = 'Context could not be saved. Reload saved contexts before retrying; no active provider change is implied.';
    } finally {
      if (alive && current === revision) saving = false;
    }
  }
  onMount(() => { mounted = true; void refresh(); });
  onDestroy(() => { alive = false; mounted = false; unsubscribe(); close(); loadRevision++; loadController.abort(); });
</script>

<section aria-label="Named Proxmox contexts">
  <h3>Proxmox named contexts</h3>
  <p>Saved configuration is separate from the running controller. Saving never tests connectivity, activates credentials, restarts the controller, or provisions a VM.</p>
  <p>HTTPS certificate and hostname verification are required. Public CA certificates and SSH host keys must be independently verified out of band; copying them is not verification.</p>
  {#if status}<p role="status">{status}</p>{/if}
  {#if restartRequired}<p role="status">Saved configuration differs from startup configuration. A controller restart is required.</p>{/if}
  <h4>Active at controller startup</h4>
  {#if activeContexts.length}<ul>{#each activeContexts as context}<li><code>{context.name}</code>: {context.endpoint}{context.defaultContext ? ' (default)' : ''}</li>{/each}</ul>
  {:else}<p>No active contexts reported. This is not a connectivity check.</p>{/if}
  <div class="actions">
    <button on:click={refresh} disabled={loading || saving}>Reload saved contexts</button>
    {#if isAdmin}<button on:click={() => open()} disabled={saving}>Add Proxmox context</button>{/if}
  </div>
  {#if loading}<p>Loading saved contexts…</p>{/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <h4>Saved contexts (not necessarily active)</h4>
  {#if contexts.length}
    <ul>{#each contexts as context (context.name)}<li>
      <strong>{context.name}</strong>{context.defaultContext ? ' (saved default)' : ''}: {context.endpoint}
      <p>Token secret: {context.hasSecret ? 'configured (not returned)' : 'missing'}. {context.tokenSecretFile ? `Controller file: ${context.tokenSecretFile}` : ''}</p>
      <p>CA: {context.caFile || 'system roots'}. {#if context.insecureSkipVerify}<strong class="error">Saved legacy configuration disables verification. Saving here restores verification.</strong>{/if}</p>
      {#if isAdmin}<button on:click={() => open(context)} disabled={saving}>Edit context {context.name}</button>{/if}
    </li>{/each}</ul>
  {:else if !loading && !error}<p>No saved named Proxmox contexts.</p>{/if}
  {#if !isAdmin}<p>Saving provider configuration requires an admin role.</p>{/if}
  {#if editing && isAdmin}
    <form on:submit|preventDefault={save}>
      <fieldset disabled={saving}>
        <legend>{existing ? 'Edit saved Proxmox context' : 'Add named Proxmox context'}</legend>
        <label>Context name<input id="pve-context-name" bind:value={form.name} disabled={existing} required /></label>
        <label>HTTPS endpoint<input id="pve-endpoint" bind:value={form.endpoint} placeholder="https://pve.example:8006" required /></label>
        <label>Default node (optional)<input id="pve-node" bind:value={form.node} /></label>
        <label>Token ID<input id="pve-token-id" bind:value={form.tokenId} required /></label>
        <label>Token secret source<select id="pve-secret-source" bind:value={form.secretMode} on:change={() => { form.tokenSecret = ''; }}>
          {#if existing}<option value="preserve">Preserve saved secret</option>{/if}
          <option value="inline">New inline secret</option><option value="file">Controller-host secret file</option>
        </select></label>
        {#if form.secretMode === 'inline'}<label>Token secret<input id="pve-token-secret" type="password" autocomplete="new-password" bind:value={form.tokenSecret} /></label>
        {:else if form.secretMode === 'file'}<label>Token secret file (controller host)<input id="pve-token-secret-file" bind:value={form.tokenSecretFile} /></label>
        {:else}<p>The saved inline or file-backed secret is preserved and never returned to this browser.</p>{/if}
        <label>Certificate trust<select id="pve-ca-source" bind:value={form.caMode} on:change={() => { form.caVerified = false; }}><option value="system">System trust roots</option><option value="file">Controller-host CA bundle</option><option value="pem">Paste verified public CA PEM</option></select></label>
        {#if form.caMode === 'file'}<label>CA bundle file (controller host)<input id="pve-ca-file" bind:value={form.caFile} /></label>{/if}
        {#if form.caMode === 'pem'}
          <label>Public CA PEM<textarea id="pve-ca-pem" bind:value={form.caPem} on:input={() => { form.caVerified = false; }}></textarea></label>
          <label class="check"><input id="pve-ca-verified" type="checkbox" bind:checked={form.caVerified} />I independently verified this public CA certificate out of band.</label>
        {/if}
        <h4>Snippet SSH bootstrap</h4>
        <p>Map each Proxmox node to its SSH host. The following user and file paths are controller-host settings shared by these node mappings. Authorize the controller's public key on those hosts out of band; this form does not install keys or accept host keys automatically.</p>
        {#each form.hosts as row, index}
          <div class="mapping">
            <label>Proxmox node<input aria-label={`Snippet node ${index + 1}`} bind:value={row.node} /></label>
            <label>SSH host<input aria-label={`Snippet host ${index + 1}`} bind:value={row.host} /></label>
            <button type="button" on:click={() => { form.hosts = form.hosts.filter((_, i) => i !== index); }}>Remove node</button>
          </div>
        {/each}
        <button type="button" on:click={() => { form.hosts = [...form.hosts, { node: '', host: '' }]; }}>Add snippet SSH node</button>
        <label>Snippet SSH user<input id="pve-ssh-user" bind:value={form.user} /></label>
        <label>Snippet SSH identity file (controller host)<input id="pve-ssh-identity" bind:value={form.identityFile} /></label>
        <label>Snippet host trust<select id="pve-hosts-source" bind:value={form.knownHostsMode} on:change={() => { form.hostsVerified = false; }}><option value="file">Controller-host known_hosts file</option><option value="paste">Paste verified public known_hosts entries</option></select></label>
        {#if form.knownHostsMode === 'file'}<label>Snippet known_hosts file (controller host)<input id="pve-known-hosts-file" bind:value={form.knownHostsFile} /></label>
        {:else}
          <label>Public known_hosts entries<textarea id="pve-known-hosts" bind:value={form.knownHosts} on:input={() => { form.hostsVerified = false; }}></textarea></label>
          <label class="check"><input id="pve-hosts-verified" type="checkbox" bind:checked={form.hostsVerified} />I independently verified these SSH host keys out of band.</label>
        {/if}
        <label class="check"><input id="pve-default" type="checkbox" bind:checked={form.setDefault} />Make this the saved default context</label>
        <p>Unchecked leaves the existing default choice unchanged. Saved settings become active only after an explicit controller restart.</p>
        <button type="submit">Save context</button>
      </fieldset>
      <button type="button" on:click={cancel}>{saving ? 'Cancel local request' : 'Cancel context edit'}</button>
    </form>
  {/if}
</section>

<style>
  section { margin-block: 1.5rem; }
  fieldset { display: grid; gap: 0.8rem; border: 1px solid #7775; border-radius: 6px; max-width: 48rem; }
  label { display: grid; gap: 0.3rem; }
  input, select, textarea { background: var(--bg, #16191e); color: inherit; border: 1px solid #7778; padding: 0.45rem; border-radius: 4px; min-width: 0; }
  textarea { min-height: 7rem; font-family: monospace; }
  .check { display: flex; align-items: baseline; }
  .actions, .mapping { display: flex; gap: 0.7rem; flex-wrap: wrap; align-items: end; }
  .error { color: var(--danger, #f87171); }
  code, p { overflow-wrap: anywhere; }
  @media (prefers-color-scheme: light) {
    input, select, textarea { background: #fff; border-color: #ccc; }
  }
</style>
