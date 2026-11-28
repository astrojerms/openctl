<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { stringify } from 'yaml';
  import { auth, canMutate } from '../lib/auth';
  import { canEditDesired, desiredMutationHint } from '../lib/authority';
  import { discovery, inventoryApi, UnauthorizedError, type DiscoveryContext, type DryRunApplyResponse, type Operation, type Resource, type SavedResourceMetadata } from '../lib/api';
  import { createSavedReview, DeploymentReview, discardSavedReview, failedReviewOperation, loadReviewBinding, readSavedReview, reviewError, type ReviewBinding, type ReviewState, type SavedReview } from '../lib/deploymentReview';
  import { jellyfinDeployment, type JellyfinInputs } from '../lib/jellyfin';
  import { APP_API, VM_API, REVIEW_KEYS, type DeploymentStep } from '../lib/deployment';
  import { routeHref } from '../lib/router';
  import { applicationCheckBadge, applicationChecks, applicationReadiness } from '../lib/detailState';
  import { deploymentArchive, deploymentManifest } from '../lib/deploymentExport';
  import DeploymentPreview from '../components/DeploymentPreview.svelte';
  import PlacementPicker from '../components/PlacementPicker.svelte';
  import ManagedAccess from '../components/ManagedAccess.svelte';
  import type { SSHAccess } from '../lib/provisioning';

  let input: JellyfinInputs = {
    name: 'jellyfin', vmName: '', createVM: false, context: '', node: '', templateVMID: 0,
    cpuCores: 4, memoryMiB: 4096, diskGiB: 32,
    storage: '', bridge: '', pciMapping: '', sshPublicKey: '', ip: 'dhcp', gateway: '',
    sshUser: 'ubuntu', privateKeyFile: '', knownHostsFile: '~/.ssh/known_hosts', image: '',
    nasServer: '', nasShare: '', nasMediaPath: '', secretProvider: 'file', nasSecret: '',
    adminUser: '', adminSecret: '', viewerUser: '', viewerSecret: '',
    expose: false, hostname: '', tunnel: '', accountId: '', zoneId: '',
  };
  let contexts: DiscoveryContext[] = [];
  let vms: SavedResourceMetadata[] = [];
  let loadingVMs = true;
  let vmError = '';
  let loadingContexts = true;
  let contextError = '';
  let vmRequests = new AbortController();
  let contextRequests = new AbortController();
  let dedicated = false;
  let trustedKey = false;
  let publicConsent = false;
  let steps: DeploymentStep[] = [];
  let index = 0;
  let preview: DryRunApplyResponse | null = null;
  let checkedGates: Record<string, boolean> = {};
  let error = '';
  let busy = false;
  let loadingRecovery = true;
  let binding: ReviewBinding | null = null;
  let savedCandidate: SavedReview | null = null;
  let savedPresent = false;
  let savedError = '';
  let recoveryError = '';
  let engine: DeploymentReview | null = null;
  let state: ReviewState | null = null;
  let operation: Operation | null = null;
  let observed: Resource | null = null;
  let verified = false;
  let destroyed = false;
  let placementValid = false;
  let accessMode: 'managed' | 'advanced' = 'managed';
  let preparedAccess: SSHAccess | null = null;
  function accessModeChanged() {
    preparedAccess = null; input.sshPublicKey = ''; input.privateKeyFile = ''; input.knownHostsFile = '';
    dedicated = false; trustedKey = false; publicConsent = false; checkedGates = {};
  }

  onMount(() => {
    void refreshRecovery();
    void loadSavedVMs();
    void loadContexts();
  });
  onDestroy(() => {
    destroyed = true;
    vmRequests.abort();
    contextRequests.abort();
    engine?.dispose();
  });

  function inventoryFailure(err: unknown) {
    if (!(err instanceof UnauthorizedError)) return false;
    auth.set({ kind: 'signed-out' });
    return true;
  }
  async function loadSavedVMs() {
    if (destroyed || busy) return;
    vmRequests.abort();
    const request = vmRequests = new AbortController();
    loadingVMs = true; vmError = '';
    if (!input.createVM) { input.vmName = ''; dedicated = false; trustedKey = false; }
    try {
      const inventory = await inventoryApi.list(VM_API, 'VirtualMachine', { signal: request.signal });
      if (destroyed || request !== vmRequests) return;
      vms = (inventory.resources ?? []).slice().sort((a, b) => a.metadata.name.localeCompare(b.metadata.name));
    } catch (err) {
      if (destroyed || request !== vmRequests || inventoryFailure(err)) return;
      vms = [];
      vmError = reviewError(err);
    } finally { if (!destroyed && request === vmRequests) loadingVMs = false; }
  }
  async function loadContexts() {
    if (destroyed || busy) return;
    contextRequests.abort();
    const request = contextRequests = new AbortController();
    loadingContexts = true; contextError = '';
    try {
      const response = await discovery.contexts(undefined, { signal: request.signal });
      if (destroyed || request !== contextRequests) return;
      contexts = response.contexts ?? [];
      if (!contexts.some((context) => context.name === input.context)) {
        input.context = contexts.find((context) => context.defaultContext)?.name ?? contexts[0]?.name ?? '';
        if (input.createVM) { dedicated = false; trustedKey = false; }
      }
    } catch (err) {
      if (destroyed || request !== contextRequests || inventoryFailure(err)) return;
      contexts = [];
      contextError = reviewError(err);
    } finally { if (!destroyed && request === contextRequests) loadingContexts = false; }
  }
  async function refreshRecovery() {
    loadingRecovery = true; recoveryError = ''; savedError = ''; binding = null; savedCandidate = null;
    try {
      savedPresent = window.sessionStorage.getItem(REVIEW_KEYS.jellyfin) !== null;
      binding = await loadReviewBinding();
      if (!destroyed) savedCandidate = readSavedReview('jellyfin', window.sessionStorage, binding);
    } catch (err) {
      if (savedPresent && binding) savedError = reviewError(err);
      else recoveryError = reviewError(err);
    } finally { loadingRecovery = false; }
  }
  function changed(value: ReviewState) {
    if (destroyed) return;
    if (preview !== value.preview) { checkedGates = {}; dedicated = false; trustedKey = false; publicConsent = false; }
    state = value;
    steps = value.saved.steps; index = value.saved.cursor;
    preview = value.preview; operation = value.operation;
    observed = value.observed; verified = value.verified;
  }
  function activate(saved: SavedReview) {
    engine?.dispose();
    engine = new DeploymentReview('jellyfin', window.sessionStorage, saved, { canApply: () => $canEditDesired, changed });
    changed(engine.state);
  }
  async function run(action: () => Promise<void>) {
    if (busy) return;
    busy = true; error = '';
    try { await action(); } catch (err) { if (!destroyed) error = reviewError(err); }
    finally { busy = false; }
  }
  $: current = steps[index];
  $: stepDone = verified && operation?.status === 'succeeded';
  $: allDone = steps.length > 0 && index === steps.length - 1 && stepDone;
  $: gatesSatisfied = (preview?.requiredGates ?? []).every((gate) => checkedGates[gate]);
  $: publicReview = steps.some((step) => step.resource.kind === 'TunnelRoute');
  $: trustedKeyRequired = !!current && !(current.resource.apiVersion === VM_API && current.resource.kind === 'VirtualMachine');
  $: consentSatisfied = dedicated && (!trustedKeyRequired || trustedKey) && (!publicReview || publicConsent);
  $: previewReviewed = verified && !!preview?.operation && !(preview.validationErrors?.length) && !(preview.fieldErrors?.length);
  $: validPreview = previewReviewed && gatesSatisfied && consentSatisfied;
  $: monitorOnly = !!operation && ['pending', 'running'].includes(operation.status);
  $: uncertain = !!state?.saved.steps[index]?.attempt && !operation;
  $: applicationReady = current?.resource.apiVersion !== APP_API || applicationReadiness(observed?.status) === 'ready';
  $: checks = applicationChecks(observed?.status);
  $: applicationName = steps.find((step) => step.resource.kind === 'Jellyfin')?.resource.metadata.name ?? input.name;
  $: appTarget = steps.find((step) => step.resource.kind === 'Jellyfin')?.resource.spec?.target as { privateKeyFile?: string; knownHostsFile?: string; host?: { $ref?: { name?: string } } } | undefined;
  $: guestName = steps.find((step) => step.resource.kind === 'VirtualMachine')?.resource.metadata.name ?? appTarget?.host?.$ref?.name ?? input.vmName;
  $: if (!$canEditDesired) { dedicated = false; trustedKey = false; publicConsent = false; checkedGates = {}; }

  function saveDownload(blob: Blob, filename: string) {
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url; link.download = filename; link.click();
    setTimeout(() => URL.revokeObjectURL(url), 0);
  }
  function download(declarations: DeploymentStep[] = steps) {
    if (!declarations.length) return;
    const name = (declarations.find((step) => step.resource.kind === 'Jellyfin')?.resource.metadata.name ?? input.name).replace(/[^a-z0-9-]/gi, '-');
    saveDownload(new Blob([deploymentArchive(declarations)], { type: 'application/zip' }), `${name}-deployment.zip`);
  }
  function downloadCurrent() {
    if (!current) return;
    const file = deploymentManifest(current, index);
    saveDownload(new Blob([file.yaml], { type: 'application/yaml' }), file.filename);
  }
  async function prepare() {
    await run(async () => {
      if (input.createVM) {
        if (loadingContexts || contextError || !contexts.some((context) => context.name === input.context)) throw new Error('Load and select an active Proxmox context before reviewing a new VM.');
        if (!placementValid) throw new Error('Observe and select this node, template, storage and bridge, and confirm the source image before preparing a new guest.');
      } else if (loadingVMs || vmError || !vms.some((vm) => vm.metadata.name === input.vmName)) {
        throw new Error('Load saved VM inventory and explicitly select a saved VM before preparing this review. Saved names are not live readiness evidence.');
      }
      if (accessMode === 'managed' && (!preparedAccess || preparedAccess.vmName !== input.vmName
        || preparedAccess.privateKeyFile !== input.privateKeyFile || preparedAccess.knownHostsFile !== input.knownHostsFile)) throw new Error('Prepare or explicitly select managed access for this exact VM first.');
      steps = jellyfinDeployment(input);
      index = 0; preview = null; operation = null; observed = null; verified = false;
      // Keep declarations downloadable even when capability/storage preflight fails.
      binding = await loadReviewBinding();
      if (window.sessionStorage.getItem(REVIEW_KEYS.jellyfin) !== null) throw new Error('A saved review already exists in this tab. Resume or discard it before preparing another deployment.');
      activate(createSavedReview('jellyfin', binding, steps));
      engine!.save();
      savedPresent = true;
      await engine!.review();
    });
  }
  async function resumeSaved() {
    dedicated = false; trustedKey = false; publicConsent = false; checkedGates = {};
    await run(async () => {
      const currentBinding = await loadReviewBinding();
      const saved = readSavedReview('jellyfin', window.sessionStorage, currentBinding);
      if (!saved) throw new Error('The saved review is no longer present.');
      binding = currentBinding;
      activate(saved);
      savedCandidate = null;
      await engine!.resume();
    });
  }
  async function review() {
    dedicated = false; trustedKey = false; publicConsent = false; checkedGates = {};
    await run(async () => {
      if (!engine) throw new Error('Recovery is unavailable. Download these declarations, restore controller capability/session storage and start a fresh review.');
      engine.save();
      await engine.review();
    });
  }
  async function apply() {
    await run(async () => {
      if (!engine) throw new Error('Save a recoverable review before submitting.');
      try {
        await engine.submit({ dedicated, trustedKey, publicExposure: publicConsent, gates: { ...checkedGates } });
      } finally {
        dedicated = false; trustedKey = false; publicConsent = false; checkedGates = {};
      }
      if (engine.state.operation) await engine.observe();
    });
  }
  async function observe() { await run(async () => { if (engine) await engine.observe(); }); }
  async function refreshHealth() { await run(async () => { if (engine) await engine.refreshHealth(); }); }
  async function next() {
    dedicated = false; trustedKey = false; publicConsent = false; checkedGates = {};
    await run(async () => { if (engine) await engine.next(); });
  }
  function discard() {
    error = '';
    try {
      discardSavedReview('jellyfin', window.sessionStorage);
      engine?.dispose(); engine = null; state = null; savedCandidate = null;
      savedPresent = false; savedError = ''; steps = []; index = 0;
      preview = null; operation = null; observed = null; verified = false;
      dedicated = false; trustedKey = false; publicConsent = false; checkedGates = {};
    } catch {
      error = 'Cannot clear this tab’s saved review. Enable session storage or clear it in browser settings. Existing controller work and infrastructure are unchanged.';
    }
  }
</script>

<section>
  <header>
    <h2>Deploy Jellyfin</h2>
    <p>Dedicated GPU VM → protected media mount → application → optional public hostname.</p>
  </header>
  <p class="notice">OpenCtl manages each resource independently. Failure does not roll back the VM or delete media. Updates and recovery remain available from resource details.</p>
  <p class="notice">Prepared reviews and request identities are saved only in this browser tab (session storage), bound to this controller and signed-in user. Reloading or navigating back offers recovery, never an automatic Apply. Download declarations before closing the tab. Discarding a review never cancels controller work or removes infrastructure.</p>
  {#if loadingRecovery}<p>Checking controller recovery capability and this tab’s saved review…</p>{/if}
  {#if recoveryError}<p class="error" role="alert">{recoveryError}</p><button on:click={refreshRecovery} disabled={busy || loadingRecovery}>Check recovery access again</button>{/if}
  {#if savedError}<p class="error" role="alert">{savedError}</p>{/if}
  {#if steps.length > 0 || savedCandidate}
    <p class="hint">ZIP: one numbered YAML file per stage. Initial and final application files are separate versions; preview and apply individually. Keep exports private and outside watched GitOps directories. Exports are not request recovery or Apply permission.</p>
  {/if}

  {#if steps.length === 0 && savedPresent}
    <aside class="notice">
      <h3>Saved deployment review</h3>
      <p>No infrastructure will be changed by resuming. Accepted work is looked up on the controller; readiness, preview and all permissions must be checked again.</p>
      {#if savedCandidate}
        <button class="primary" on:click={resumeSaved} disabled={busy || loadingRecovery}>Resume saved review</button>
        <button on:click={() => download(savedCandidate?.steps ?? [])} disabled={busy}>Download saved manifests (.zip)</button>
      {/if}
      <button on:click={discard} disabled={busy}>Discard browser review (keeps controller work)</button>
    </aside>
  {:else if steps.length === 0}
    <form on:submit|preventDefault={prepare}>
      <fieldset disabled={busy || !$canMutate}>
        <legend>1. Dedicated Ubuntu 24.04 GPU guest</legend>
        <label>Application name <input bind:value={input.name} required pattern="[a-z][a-z0-9-]*" /></label>
        <label class="check"><input type="checkbox" bind:checked={input.createVM} /> Provision a new VM</label>
        {#if input.createVM}
          <label>VM name <input bind:value={input.vmName} required /></label>
          <label>Proxmox context <select bind:value={input.context} required disabled={loadingContexts || !!contextError}><option value="">Select context</option>{#each contexts as ctx}<option value={ctx.name}>{ctx.name}</option>{/each}</select></label>
          {#if loadingContexts}<p role="status">Loading active provider contexts…</p>
          {:else if contextError}<p class="error" role="alert">Active contexts unavailable: {contextError}</p><button type="button" on:click={loadContexts}>Retry provider contexts</button>
          {:else if contexts.length === 0}<p class="hint">No active Proxmox contexts. Configure a provider and restart the controller.</p>{/if}
          <PlacementPicker context={input.context} bind:node={input.node} bind:templateVMID={input.templateVMID} bind:storage={input.storage} bind:bridge={input.bridge} bind:valid={placementValid} />
          <label>VM CPU cores <input type="number" min="1" step="1" bind:value={input.cpuCores} required /></label>
          <label>VM memory (MiB) <input type="number" min="512" step="1" bind:value={input.memoryMiB} required /></label>
          <label>VM OS disk (GiB) <input type="number" min="1" step="1" bind:value={input.diskGiB} required /></label>
          <label>Verified PCI/GPU resource mapping <input bind:value={input.pciMapping} required /></label>
          <label>Guest IP (dhcp or reserved CIDR) <input bind:value={input.ip} required /></label>
          {#if input.ip !== 'dhcp'}<label>Gateway <input bind:value={input.gateway} required /></label>{/if}
          <p class="hint">Defaults: 4 CPU cores, 4096 MiB RAM, 32 GiB OS disk; choose capacity that fits your workload and is at least the template's existing disk size. Preview does not reserve host/storage capacity. UEFI/q35 and GPU passthrough remain configured. Host IOMMU/VFIO and the PCI mapping must already be prepared; OpenCtl does not disconnect host hardware automatically. Existing guests are not resized by this wizard.</p>
        {:else}
          <label>Saved managed VM <select bind:value={input.vmName} required disabled={loadingVMs || !!vmError}><option value="">Select a saved VM</option>{#each vms as vm}<option value={vm.metadata.name}>{vm.metadata.name}</option>{/each}</select></label>
          {#if loadingVMs}<p role="status">Loading saved VM inventory…</p>
          {:else if vmError}<p class="error" role="alert">Saved VM inventory unavailable: {vmError}</p>
          {:else if vms.length === 0}<p class="hint">No saved VirtualMachine intent. Discover and adopt an existing VM or provision a new dedicated guest.</p>{/if}
          <button type="button" on:click={loadSavedVMs} disabled={loadingVMs}>Refresh saved VM choices</button>
          <p class="hint">These names come from saved intent, not a live provider scan or proof of GPU/SSH readiness. Preview resolves only the selected VM reference; an unavailable guest blocks review instead of replanning unrelated infrastructure. <a href={routeHref({ name: 'discover' })}>Discover and adopt an existing VM first.</a></p>
        {/if}
        <label>SSH user <input bind:value={input.sshUser} required /></label>
        <label>SSH access setup <select bind:value={accessMode} on:change={accessModeChanged}><option value="managed">Guided controller-managed identity and guest trust</option><option value="advanced">Advanced existing controller-host paths</option></select></label>
        {#if accessMode === 'managed'}
          <ManagedAccess vmName={input.vmName} bind:prepared={preparedAccess} bind:publicKey={input.sshPublicKey} bind:privateKeyFile={input.privateKeyFile} bind:knownHostsFile={input.knownHostsFile} />
          <p>The public key is included in new-guest cloud-init. Existing guests require explicit out-of-band public-key authorization; preparing access never installs a key or proves GPU/SSH readiness.</p>
        {:else}
          {#if input.createVM}<label>Guest SSH public key <textarea bind:value={input.sshPublicKey} required rows="2"></textarea></label>{/if}
          <label>Controller-side SSH private key file <input bind:value={input.privateKeyFile} required /></label>
          <label>Controller-side verified known_hosts file <input bind:value={input.knownHostsFile} required /></label>
        {/if}
        <p>Prepare intent first. Dedicated-guest authorization, verified guest trust and any public exposure require fresh confirmation against each resource preview. No trust-on-first-use or automatic GPU reassignment.</p>
        <p class="hint">A newly installed GPU driver may require an operator-controlled guest reboot. Reapply the same reviewed application afterwards; OpenCtl never reboots or destroys the VM automatically.</p>
      </fieldset>

      <fieldset disabled={busy || !$canMutate}>
        <legend>2. Application, media and secrets</legend>
        <label>Official pinned image <input bind:value={input.image} placeholder="jellyfin/jellyfin@sha256:…" required /></label>
        <p class="hint">Use the published digest for your chosen official image version. No moving latest tag is selected for you.</p>
        <label>NAS hostname/address <input bind:value={input.nasServer} required /></label>
        <label>SMB share <input bind:value={input.nasShare} required /></label>
        <label>Media subdirectory (empty = share root) <input bind:value={input.nasMediaPath} placeholder="e.g. video" /></label>
        <label>Secret provider <input bind:value={input.secretProvider} required /></label>
        <label>SMB credentials secret key <input bind:value={input.nasSecret} required /></label>
        <p class="hint">The SMB secret contains a credentials file (username=… and password=…). Media is mounted read-only; configuration and cache stay on the guest disk.</p>
        <label>Admin username <input bind:value={input.adminUser} required autocomplete="off" /></label>
        <label>Admin password secret key <input bind:value={input.adminSecret} required /></label>
        <label>Viewer username <input bind:value={input.viewerUser} required autocomplete="off" /></label>
        <label>Viewer password secret key <input bind:value={input.viewerSecret} required /></label>
        <p class="hint">Enter secret references, never passwords. Values are resolved transiently on the controller and delivered only to the dedicated guest.</p>
      </fieldset>

      <fieldset disabled={busy || !$canMutate}>
        <legend>3. Optional domain exposure</legend>
        <label class="check"><input type="checkbox" bind:checked={input.expose} /> Publish through an existing Cloudflare tunnel</label>
        {#if input.expose}
          <label>Public hostname <input bind:value={input.hostname} required /></label>
          <label>Existing connected Tunnel resource name <input bind:value={input.tunnel} required /></label>
          <label>Cloudflare account ID (unless provider default) <input bind:value={input.accountId} /></label>
          <label>Cloudflare zone ID (unless provider default) <input bind:value={input.zoneId} /></label>
          <p class="hint">The tunnel's connector must already reach the guest's HTTP origin. Route and DNS are previewed separately after the application exists. A DNS record is not proof of public reachability.</p>
          <label class="check"><input type="checkbox" bind:checked={publicConsent} required /> I authorize publishing this application at this hostname, after reviewing its access policy.</label>
        {/if}
      </fieldset>
      <button class="primary" disabled={busy || loadingRecovery || !$canMutate || (input.createVM ? loadingContexts || !!contextError || !placementValid : loadingVMs || !!vmError)}>Prepare and save deployment review</button>
    </form>
  {:else}
    <ol class="steps">{#each steps as step, i}<li class:active={i === index} class:done={verified && (i < index || (i === index && stepDone))}>{step.title}</li>{/each}</ol>
    <div class="actions">
      <button on:click={() => download()}>Download staged manifests (.zip)</button>
      <button on:click={downloadCurrent} disabled={!current}>Download current stage YAML</button>
    </div>
    {#if current}
      <h3>{index + 1}. {current.title}</h3>
      <pre>{stringify(current.resource)}</pre>
      <fieldset disabled={busy}><ManagedAccess mode="verify" vmName={guestName} privateKeyFile={typeof appTarget?.privateKeyFile === 'string' ? appTarget.privateKeyFile : ''} knownHostsFile={typeof appTarget?.knownHostsFile === 'string' ? appTarget.knownHostsFile : ''} onprepared={() => { dedicated = false; trustedKey = false; publicConsent = false; checkedGates = {}; }} /></fieldset>
      {#if state?.saved.steps[index]?.attempt}<p>Saved request: <code>{state.saved.steps[index].attempt?.requestId}</code>. Keep this identity when recovering an uncertain submission.</p>{/if}
      {#if uncertain}<p class="notice">This request has no confirmed operation yet. Look it up first. If the controller still reports NotFound, a fresh review can explicitly retransmit the exact same request ID; a new ID must not be used.</p>{/if}
      {#if failedReviewOperation(operation)}<p class="notice">This Apply ended without success. Inspect partial infrastructure first. Refresh the preview and confirm permissions to explicitly retry with a new request ID. No rollback or cleanup is automatic.</p>{/if}
      {#if state?.blocker}
        {@const blocker = state.blocker}
        <aside class="notice" aria-label="Blocking deployment resource">
          <h4>Blocked by {blocker.target.kind}/{blocker.target.name}</h4>
          <p><code>{blocker.target.apiVersion}</code>{' '}<code>[{blocker.code}]</code></p>
          <p>{blocker.message}</p>
          {#if blocker.detail}<p>{blocker.detail}</p>{/if}
          {#if blocker.checks.length}
            <ul class="health" aria-label="Dependency readiness checks">{#each blocker.checks as check}
              {@const badge = applicationCheckBadge(check.state)}
              <li class="health-{badge.tone}"><strong>{check.name}: {badge.label}</strong> — {check.message || 'No readiness evidence'}</li>
            {/each}</ul>
          {/if}
          <div class="actions">
            <a href={routeHref({ name: 'detail', apiVersion: blocker.target.apiVersion, kind: blocker.target.kind, resourceName: blocker.target.name })}>Inspect blocking resource</a>
            <button on:click={review} disabled={busy}>Recheck prerequisites</button>
          </div>
          <p class="hint">Inspection only. Accepted work and request identities are unchanged. Repair the resource, then recheck for a fresh preview and renewed consent.</p>
        </aside>
      {/if}
      <DeploymentPreview {preview} reviewed={previewReviewed}>
          {#each preview?.requiredGates ?? [] as gate}<label class="check"><input type="checkbox" bind:checked={checkedGates[gate]} disabled={busy} /> Explicitly allow {gate}</label>{/each}
          <label class="check"><input type="checkbox" bind:checked={dedicated} disabled={busy} /> I confirm this dedicated guest and authorize the reviewed guest configuration.</label>
          {#if trustedKeyRequired}<label class="check"><input type="checkbox" bind:checked={trustedKey} disabled={busy} /> I verified this guest’s SSH host key in the controller’s known_hosts.</label>{/if}
          {#if publicReview}<label class="check"><input type="checkbox" bind:checked={publicConsent} disabled={busy} /> I freshly authorize the declared public hostname and access policy.</label>{/if}
      </DeploymentPreview>
      {#if operation}<p>Operation <code>{operation.id}</code>: <strong>{operation.status}</strong>. Leaving this page does not cancel it.</p>{/if}
      {#if operation?.error}<p class="error" role="alert">{operation.error}</p>{/if}
      {#if checks.length}
        <ul class="health">{#each checks as check}
          {@const badge = applicationCheckBadge(check.state)}
          <li class="health-{badge.tone}"><strong>{check.name}: {badge.label}</strong> — {check.message || 'No readiness evidence'}</li>
        {/each}</ul>
      {/if}
      {#if !stepDone}
        <div class="actions">
          <button on:click={observe} disabled={busy || !state?.saved.steps[index]?.attempt}>Look up / observe saved request</button>
          <button on:click={review} disabled={busy || monitorOnly || operation?.status === 'succeeded'}>{failedReviewOperation(operation) ? 'Review explicit retry' : 'Refresh preview'}</button>
          <button class="primary" on:click={apply} disabled={busy || !validPreview || !$canEditDesired} title={!$canEditDesired ? $desiredMutationHint : ''}>{busy ? 'Working…' : uncertain ? 'Retransmit SAME reviewed request' : failedReviewOperation(operation) ? 'Retry freshly reviewed step (new request ID)' : 'Apply reviewed step'}</button>
        </div>
      {:else if !applicationReady}
        <p class="notice">The configuration operation succeeded, but application readiness has not been proven. Resolve the reported checks before publishing or proceeding.</p>
        <div class="actions">
          <button on:click={refreshHealth} disabled={busy}>Refresh health</button>
          <a href={routeHref({ name: 'detail', apiVersion: current.resource.apiVersion, kind: current.resource.kind, resourceName: current.resource.metadata.name })}>Inspect and repair resource configuration</a>
        </div>
      {:else if !allDone}
        <button class="primary" on:click={next} disabled={busy}>Preview next resource</button>
      {:else}
        <p class="success">Application readiness checks passed. GPU transcoding still needs a real playback test.</p>
        <a href={routeHref({ name: 'detail', apiVersion: APP_API, kind: 'Jellyfin', resourceName: applicationName })}>Open application health, logs and lifecycle controls</a>
      {/if}
    {/if}
    {#if !busy}<p><button on:click={discard}>Discard / start a new browser review (keeps controller work and infrastructure)</button></p>{/if}
  {/if}
  {#if error && error !== state?.blocker?.message}<p class="error" role="alert">{error}</p>{/if}
</section>

<style>
  section { max-width: 70rem; }
  header h2 { margin: 0; }
  header p, .hint { color: #888; }
  .notice { border-left: 3px solid #c8a24a; padding: 0.8rem 1rem; background: rgba(200,162,74,.08); }
  form { display: grid; gap: 1rem; }
  fieldset { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1rem; border: 1px solid #555; border-radius: 6px; padding: 1rem; }
  legend { padding: 0 .5rem; font-weight: 600; }
  label { display: flex; flex-direction: column; gap: .35rem; font-size: .9rem; }
  input, select, textarea { box-sizing: border-box; width: 100%; padding: .55rem; border: 1px solid #666; border-radius: 4px; background: transparent; color: inherit; font: inherit; }
  .check { grid-column: 1 / -1; flex-direction: row; align-items: flex-start; }
  .check input { width: auto; margin-top: .2rem; }
  .hint { grid-column: 1 / -1; margin: 0; font-size: .85rem; }
  button { width: fit-content; padding: .55rem .9rem; cursor: pointer; }
  button:disabled { cursor: default; opacity: .5; }
  .primary { background: #336fc2; color: white; border: 1px solid #336fc2; border-radius: 4px; }
  pre { overflow: auto; max-height: 28rem; background: rgba(127,127,127,.08); padding: 1rem; border-radius: 4px; }
  .steps { display: flex; flex-wrap: wrap; gap: .7rem 2rem; padding-left: 1.2rem; color: #888; }
  .steps .active { color: inherit; font-weight: 600; }
  .steps .done, .success, .health-good { color: #41a77a; }
  .health-warn { color: #c8a24a; }
  .actions { display: flex; gap: .6rem; margin: 1rem 0; }
  .error { color: #e76a6a; white-space: pre-wrap; }
  .health { padding: 1rem 1.5rem; border: 1px solid #555; border-radius: 4px; }
  .health li { margin: .4rem 0; }
  @media (max-width: 650px) { fieldset { grid-template-columns: 1fr; } }
</style>
