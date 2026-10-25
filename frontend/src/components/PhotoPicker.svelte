<script>
  // Picks one or many photos, uploads them immediately (with on-device resizing) and
  // exposes the resulting upload ids. Uploading early makes the final "save" instant.
  import Icon from './Icon.svelte';
  import { uploadImage } from '../lib/image.js';
  import { fileUrl } from '../lib/api.js';
  import { toastError } from '../lib/state.svelte.js';

  let { ids = $bindable([]), multiple = true, max = 12, label = 'افزودن عکس' } = $props();
  let pending = $state(0);
  let input;

  async function pick(e) {
    const files = [...e.currentTarget.files].slice(0, Math.max(0, max - ids.length));
    e.currentTarget.value = '';
    pending += files.length;
    await Promise.all(
      files.map(async (f) => {
        try {
          const up = await uploadImage(f);
          ids = multiple ? [...ids, up.id] : [up.id];
        } catch (err) {
          toastError(err);
        } finally {
          pending--;
        }
      }),
    );
  }

  const remove = (id) => (ids = ids.filter((x) => x !== id));
</script>

<div class="photos" class:single={!multiple}>
  {#each ids as id (id)}
    <div class="thumb fade-in">
      <img src={fileUrl(id)} alt="" loading="lazy" />
      <button type="button" class="rm" onclick={() => remove(id)} aria-label="حذف عکس"><Icon name="close" size={14} /></button>
    </div>
  {/each}
  {#each Array(pending) as _}
    <div class="thumb skeleton"></div>
  {/each}
  {#if (multiple && ids.length + pending < max) || (!multiple && !ids.length && !pending)}
    <button type="button" class="add" onclick={() => input.click()}>
      <Icon name="camera" size={24} />
      <span>{label}</span>
    </button>
  {/if}
  <input bind:this={input} type="file" accept="image/*" {multiple} onchange={pick} hidden />
</div>

<style>
  .photos { display: grid; grid-template-columns: repeat(auto-fill, minmax(88px, 1fr)); gap: 8px; }
  .photos.single { grid-template-columns: 1fr; }
  .thumb, .add { position: relative; aspect-ratio: 1; border-radius: 14px; overflow: hidden; }
  .single .thumb, .single .add { aspect-ratio: 16 / 9; }
  .thumb img { width: 100%; height: 100%; object-fit: cover; }
  .add {
    border: 1.5px dashed var(--brand-tint); background: var(--surface-2); color: var(--brand);
    display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 4px;
    font-size: 12px; font-weight: 700; cursor: pointer;
  }
  .rm {
    position: absolute; top: 6px; inset-inline-end: 6px; width: 26px; height: 26px; border-radius: 50%; border: 0;
    background: rgb(0 0 0 / .55); color: #fff; display: grid; place-items: center; cursor: pointer;
  }
</style>
