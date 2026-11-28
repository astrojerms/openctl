<script lang="ts">
  import ManagedAccess from './ManagedAccess.svelte';
  import type { SSHAccess } from '../lib/provisioning';
  export let vmName = 'media';
  export let mode: 'prepare' | 'verify' = 'prepare';
  export let knownHostsFile = '';
  export let privateKeyFile = '';
  export let publicKey = '';
  export let prepared: SSHAccess | null = null;
  export let onprepared: ((access: SSHAccess) => void) | undefined = undefined;
</script>

<label>Consumer VM name<input aria-label="Consumer VM name" bind:value={vmName} /></label>
<label>Consumer known_hosts path<input aria-label="Consumer known_hosts path" bind:value={knownHostsFile} /></label>
<label>Consumer access mode<select aria-label="Consumer access mode" bind:value={mode}><option value="prepare">prepare</option><option value="verify">verify</option></select></label>
<output aria-label="Consumer private key path">{privateKeyFile}</output>
<output aria-label="Consumer public key">{publicKey}</output>
<ManagedAccess {vmName} {mode} {onprepared} bind:prepared bind:publicKey bind:privateKeyFile bind:knownHostsFile />
