<script>
  // Phosphor duotone icons (MIT): rounded, soft and minimal. Only the icons imported here are bundled.
  // weight="fill" is used for active states, e.g. the current tab.
  import home_duotone from '@phosphor-icons/core/assets/duotone/house-duotone.svg?raw';
  import home_fill from '@phosphor-icons/core/assets/fill/house-fill.svg?raw';
  import heart_duotone from '@phosphor-icons/core/assets/duotone/heart-duotone.svg?raw';
  import heart_fill from '@phosphor-icons/core/assets/fill/heart-fill.svg?raw';
  import calendar_duotone from '@phosphor-icons/core/assets/duotone/calendar-heart-duotone.svg?raw';
  import calendar_fill from '@phosphor-icons/core/assets/fill/calendar-heart-fill.svg?raw';
  import image_duotone from '@phosphor-icons/core/assets/duotone/images-duotone.svg?raw';
  import image_fill from '@phosphor-icons/core/assets/fill/images-fill.svg?raw';
  import play_duotone from '@phosphor-icons/core/assets/duotone/game-controller-duotone.svg?raw';
  import play_fill from '@phosphor-icons/core/assets/fill/game-controller-fill.svg?raw';
  import plus_duotone from '@phosphor-icons/core/assets/duotone/plus-duotone.svg?raw';
  import gift_duotone from '@phosphor-icons/core/assets/duotone/gift-duotone.svg?raw';
  import settings_duotone from '@phosphor-icons/core/assets/duotone/gear-six-duotone.svg?raw';
  import back_duotone from '@phosphor-icons/core/assets/duotone/caret-right-duotone.svg?raw';
  import forward_duotone from '@phosphor-icons/core/assets/duotone/caret-left-duotone.svg?raw';
  import close_duotone from '@phosphor-icons/core/assets/duotone/x-duotone.svg?raw';
  import check_duotone from '@phosphor-icons/core/assets/duotone/check-duotone.svg?raw';
  import star_duotone from '@phosphor-icons/core/assets/duotone/star-duotone.svg?raw';
  import lock_duotone from '@phosphor-icons/core/assets/duotone/lock-simple-duotone.svg?raw';
  import eye_duotone from '@phosphor-icons/core/assets/duotone/eye-duotone.svg?raw';
  import link_duotone from '@phosphor-icons/core/assets/duotone/link-duotone.svg?raw';
  import camera_duotone from '@phosphor-icons/core/assets/duotone/camera-duotone.svg?raw';
  import trash_duotone from '@phosphor-icons/core/assets/duotone/trash-duotone.svg?raw';
  import edit_duotone from '@phosphor-icons/core/assets/duotone/pencil-simple-duotone.svg?raw';
  import sparkles_duotone from '@phosphor-icons/core/assets/duotone/sparkle-duotone.svg?raw';
  import refresh_duotone from '@phosphor-icons/core/assets/duotone/arrows-clockwise-duotone.svg?raw';
  import bookmark_duotone from '@phosphor-icons/core/assets/duotone/bookmark-simple-duotone.svg?raw';
  import bookmark_fill from '@phosphor-icons/core/assets/fill/bookmark-simple-fill.svg?raw';
  import share_duotone from '@phosphor-icons/core/assets/duotone/share-network-duotone.svg?raw';
  import pin_duotone from '@phosphor-icons/core/assets/duotone/map-pin-duotone.svg?raw';
  import clock_duotone from '@phosphor-icons/core/assets/duotone/clock-duotone.svg?raw';
  import wallet_duotone from '@phosphor-icons/core/assets/duotone/wallet-duotone.svg?raw';
  import copy_duotone from '@phosphor-icons/core/assets/duotone/copy-duotone.svg?raw';
  import chat_duotone from '@phosphor-icons/core/assets/duotone/chat-circle-dots-duotone.svg?raw';
  import dice_duotone from '@phosphor-icons/core/assets/duotone/dice-five-duotone.svg?raw';
  import trophy_duotone from '@phosphor-icons/core/assets/duotone/trophy-duotone.svg?raw';
  import logout_duotone from '@phosphor-icons/core/assets/duotone/sign-out-duotone.svg?raw';
  import download_duotone from '@phosphor-icons/core/assets/duotone/download-simple-duotone.svg?raw';
  import user_duotone from '@phosphor-icons/core/assets/duotone/user-duotone.svg?raw';
  import users_duotone from '@phosphor-icons/core/assets/duotone/users-duotone.svg?raw';
  import palette_duotone from '@phosphor-icons/core/assets/duotone/palette-duotone.svg?raw';
  import shield_duotone from '@phosphor-icons/core/assets/duotone/shield-check-duotone.svg?raw';
  import search_duotone from '@phosphor-icons/core/assets/duotone/magnifying-glass-duotone.svg?raw';
  import more_duotone from '@phosphor-icons/core/assets/duotone/dots-three-duotone.svg?raw';
  import sun_duotone from '@phosphor-icons/core/assets/duotone/sun-duotone.svg?raw';
  import skip_duotone from '@phosphor-icons/core/assets/duotone/skip-back-duotone.svg?raw';
  import sliders_duotone from '@phosphor-icons/core/assets/duotone/sliders-horizontal-duotone.svg?raw';

  const icons = {
    home: { duotone: home_duotone, fill: home_fill },
    heart: { duotone: heart_duotone, fill: heart_fill },
    calendar: { duotone: calendar_duotone, fill: calendar_fill },
    image: { duotone: image_duotone, fill: image_fill },
    play: { duotone: play_duotone, fill: play_fill },
    plus: { duotone: plus_duotone },
    gift: { duotone: gift_duotone },
    settings: { duotone: settings_duotone },
    back: { duotone: back_duotone },
    forward: { duotone: forward_duotone },
    close: { duotone: close_duotone },
    check: { duotone: check_duotone },
    star: { duotone: star_duotone },
    lock: { duotone: lock_duotone },
    eye: { duotone: eye_duotone },
    link: { duotone: link_duotone },
    camera: { duotone: camera_duotone },
    trash: { duotone: trash_duotone },
    edit: { duotone: edit_duotone },
    sparkles: { duotone: sparkles_duotone },
    refresh: { duotone: refresh_duotone },
    bookmark: { duotone: bookmark_duotone, fill: bookmark_fill },
    share: { duotone: share_duotone },
    pin: { duotone: pin_duotone },
    clock: { duotone: clock_duotone },
    wallet: { duotone: wallet_duotone },
    copy: { duotone: copy_duotone },
    chat: { duotone: chat_duotone },
    dice: { duotone: dice_duotone },
    trophy: { duotone: trophy_duotone },
    logout: { duotone: logout_duotone },
    download: { duotone: download_duotone },
    user: { duotone: user_duotone },
    users: { duotone: users_duotone },
    palette: { duotone: palette_duotone },
    shield: { duotone: shield_duotone },
    search: { duotone: search_duotone },
    more: { duotone: more_duotone },
    sun: { duotone: sun_duotone },
    skip: { duotone: skip_duotone },
    sliders: { duotone: sliders_duotone },
  };
  // Icons with a direction that must mirror in RTL.
  const mirrored = new Set(['logout']);

  let { name, size = 22, weight = 'duotone', class: cls = '' } = $props();

  const inner = $derived.by(() => {
    const set = icons[name];
    const raw = set?.[weight] ?? set?.duotone ?? '';
    return raw.replace(/^<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '');
  });
</script>

<svg
  class={cls}
  class:mirror={mirrored.has(name)}
  width={size}
  height={size}
  viewBox="0 0 256 256"
  fill="currentColor"
  aria-hidden="true">{@html inner}</svg>

<style>
  svg { flex: none; display: inline-block; vertical-align: middle; }
  .mirror { transform: scaleX(-1); }
</style>
