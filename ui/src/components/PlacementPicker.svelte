<script lang="ts">
  import { onDestroy } from 'svelte';
  import { provisioning, type Placement } from '../lib/provisioning';
  import { UnauthorizedError } from '../lib/api';
  import { auth } from '../lib/auth';
  import { routeHref } from '../lib/router';

  export let context = '';
  export let node = '';
  export let templateVMID = 0;
  export let storage = '';
  export let bridge = '';
  export let valid = false;
  let nodes: NonNullable<Placement['nodes']> = [];
  let placement: Placement | null = null;
  let contextSeen: string | undefined;
  let nodeSeen: string | undefined;
  let selectedTemplate = 0;
  let confirmedTemplate = false;
  let loadingNodes = false;
  let loadingPlacement = false;
  let nodesError = '';
  let placementError = '';
  let active = true;
  let nodeRequest = new AbortController();
  let placementRequest = new AbortController();

  function failure(error: unknown): string {
    if (error instanceof UnauthorizedError) auth.set({ kind: 'signed-out' });
    return error instanceof Error ? error.message : 'Placement observation unavailable.';
  }
  function clearPlacement() {
    placementRequest.abort(); placement = null; placementError = ''; loadingPlacement = false;
    templateVMID = 0; storage = ''; bridge = ''; confirmedTemplate = false;
  }
  async function loadNodes(selected = context) {
    nodeRequest.abort(); const request = nodeRequest = new AbortController();
    nodes = []; nodesError = ''; loadingNodes = !!selected;
    if (!selected) return;
    try {
      const response = await provisioning.placement(selected, '', { signal: request.signal });
      if (!active || request !== nodeRequest || selected !== context) return;
      if (response.context !== selected || response.node) throw new Error('The controller returned a different placement scope. Select the context again.');
      nodes = response.nodes ?? [];
      if (node && !nodes.some((choice) => choice.name === node)) node = '';
    } catch (error) {
      if (active && request === nodeRequest) { nodesError = failure(error); node = ''; clearPlacement(); }
    } finally { if (active && request === nodeRequest) loadingNodes = false; }
  }
  async function loadPlacement(selectedContext = context, selectedNode = node) {
    placementRequest.abort(); const request = placementRequest = new AbortController();
    placement = null; placementError = ''; loadingPlacement = !!selectedContext && !!selectedNode;
    if (!selectedContext || !selectedNode) return;
    try {
      const response = await provisioning.placement(selectedContext, selectedNode, { signal: request.signal });
      if (!active || request !== placementRequest || selectedContext !== context || selectedNode !== node) return;
      if (response.context !== selectedContext || response.node !== selectedNode) throw new Error('The controller returned a different node. Obtain a new placement observation.');
      placement = response;
      if (!placement.templates?.some((choice) => Number(choice.vmid) === templateVMID)) templateVMID = 0;
      if (!placement.storages?.some((choice) => choice.name === storage)) storage = '';
      if (!placement.bridges?.some((choice) => choice.name === bridge)) bridge = '';
    } catch (error) { if (active && request === placementRequest) placementError = failure(error); }
    finally { if (active && request === placementRequest) loadingPlacement = false; }
  }
  function refreshNodes() { node = ''; clearPlacement(); void loadNodes(); }
  function refreshPlacement() { clearPlacement(); void loadPlacement(); }
  $: if (contextSeen !== context) {
    const initial = contextSeen === undefined;
    contextSeen = context; nodeSeen = undefined;
    if (!initial) { node = ''; clearPlacement(); }
    void loadNodes();
  }
  $: if (nodeSeen !== node) {
    const initial = nodeSeen === undefined;
    nodeSeen = node;
    if (!initial) clearPlacement();
    void loadPlacement();
  }
  $: if (selectedTemplate !== templateVMID) { selectedTemplate = templateVMID; confirmedTemplate = false; }
  $: selected = placement?.templates?.find((choice) => Number(choice.vmid) === templateVMID);
  $: valid = !loadingNodes && !loadingPlacement && !nodesError && !placementError && !!context && !!node
    && placement?.context === context && placement.node === node
    && nodes.some((choice) => choice.name === node) && !!selected && confirmedTemplate
    && !!placement.storages?.some((choice) => choice.name === storage)
    && !!placement.bridges?.some((choice) => choice.name === bridge)
    && !(placement.diagnostics ?? []).some((diagnostic) => diagnostic.blocking && !diagnostic.configured);
  onDestroy(() => { active = false; nodeRequest.abort(); placementRequest.abort(); });
</script>

<div class="placement">
  <label>Proxmox node
    <select bind:value={node} required disabled={!context || loadingNodes || !!nodesError}>
      <option value="">Select an observed node</option>
      {#each nodes as choice}<option value={choice.name}>{choice.name}{choice.freeMemory ? ` · ${Math.floor(Number(choice.freeMemory) / 1048576)} MiB free` : ''}</option>{/each}
    </select>
  </label>
  {#if loadingNodes}<p role="status">Reading nodes in the selected active context…</p>{/if}
  {#if nodesError}<p class="error" role="alert">Node observation unavailable: {nodesError}</p>{/if}
  {#if context && !loadingNodes && !nodesError && !nodes.length}<p>No online nodes were reported. This is not reserved capacity.</p>{/if}
  <button type="button" on:click={refreshNodes} disabled={!context || loadingNodes}>Refresh node choices</button>
  {#if loadingPlacement}<p role="status">Reading templates, image storage and bridges on {node}…</p>{/if}
  {#if placementError}<p class="error" role="alert">Node placement unavailable: {placementError}</p>{/if}
  <label>Ubuntu 24.04 amd64 template
    <select bind:value={templateVMID} required disabled={!placement || loadingPlacement || !!placementError}>
      <option value={0}>Select an actual template</option>
      {#each placement?.templates ?? [] as choice}<option value={Number(choice.vmid)}>{choice.name || 'Unnamed template'} · VMID {choice.vmid}</option>{/each}
    </select>
  </label>
  {#if selected}
    {#each selected.disks ?? [] as disk}<p class="hint">Template {disk.device}: {disk.size || 'size unavailable'} · {disk.volume}</p>{/each}
    <label class="check"><input type="checkbox" bind:checked={confirmedTemplate} /> I confirmed this is a clean Ubuntu 24.04 amd64 cloud-init image. Its name alone is not OS or architecture evidence.</label>
  {/if}
  <label>Storage
    <select bind:value={storage} required disabled={!placement || loadingPlacement}>
      <option value="">Select active image storage</option>
      {#each placement?.storages ?? [] as choice}<option value={choice.name}>{choice.name}{choice.available ? ` · ${Math.floor(Number(choice.available) / 1073741824)} GiB available` : ''}</option>{/each}
    </select>
  </label>
  <label>Network bridge
    <select bind:value={bridge} required disabled={!placement || loadingPlacement}>
      <option value="">Select an observed bridge</option>
      {#each placement?.bridges ?? [] as choice}<option value={choice.name}>{choice.name}{choice.active ? '' : ' · inactive'}</option>{/each}
    </select>
  </label>
  {#each placement?.diagnostics ?? [] as diagnostic}<p class:error={diagnostic.blocking && !diagnostic.configured}>{diagnostic.message}</p>{/each}
  {#if placement?.diagnostics?.some((diagnostic) => diagnostic.blocking && !diagnostic.configured)}<p><a href={routeHref({ name: 'providers' })} target="_blank" rel="noopener noreferrer">Inspect provider/bootstrap setup</a>; saved changes require an explicit controller restart.</p>{/if}
  <button type="button" on:click={refreshPlacement} disabled={!context || !node || loadingPlacement}>Refresh node placement</button>
  <p class="hint">Only the selected active context/node is queried. Choices are observations, not permission, capacity reservations, a completed bootstrap or guaranteed guest connectivity. Choose a disk at least as large as the source template.</p>
</div>

<style>
  .placement { grid-column: 1 / -1; }
  label { display: flex; flex-direction: column; gap: .3rem; margin: .7rem 0; }
  .check { flex-direction: row; align-items: flex-start; }
  select { max-width: 100%; padding: .45rem; }
  .hint { color: #888; font-size: .9rem; }
  .error { color: #f87171; }
  @media (prefers-color-scheme: light) { .error { color: #b91c1c; } }
</style>
