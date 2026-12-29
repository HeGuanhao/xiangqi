// The toolbar and the cover use the same small, locally drawn line icons.
const paths = {
  book: '<path d="M12 6a10 10 0 0 0-9-1v14a10 10 0 0 1 9 1 10 10 0 0 1 9-1V5a10 10 0 0 0-9 1Zm0 0v14M6 9h3m-3 4h3m6-4h3m-3 4h3"/>',
  bulb: '<path d="M9 17h6m-5 4h4M9 17c0-4-4-4-4-9a7 7 0 0 1 14 0c0 5-4 5-4 9M10 9l2 2m2-2-2 2v5"/>',
  trend: '<path d="M3 4v16h18M6 14l4-5 4 3 6-7"/>',
  caret: '<path d="m6 9 6 6 6-6"/>',
  speaker: '<path d="M3 9v6h4l5 4V5L7 9zM16 8.5a5 5 0 0 1 0 7M19 5.5a9 9 0 0 1 0 13"/>',
  muted: '<path d="M3 9v6h4l5 4V5L7 9zM16.5 9.5l5 5m0-5-5 5"/>',
  columns: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M13 9v11"/>',
  sliders: '<path d="M4 6h5m4 0h7M4 12h10m4 0h2M4 18h2m4 0h10"/><circle cx="11" cy="6" r="2"/><circle cx="16" cy="12" r="2"/><circle cx="8" cy="18" r="2"/>',
  first: '<path d="M6 5v14m12-13-7 6 7 6"/>',
  prev: '<path d="m15 6-6 6 6 6"/>',
  next: '<path d="m9 6 6 6-6 6"/>',
  last: '<path d="M18 5v14M6 6l7 6-7 6"/>',
  enter: '<path d="M20 5v9H4m5-5-5 5 5 5"/>',
  flag: '<path d="M5 21V4m0 1c5-5 9 4 15-1v10c-6 5-10-4-15 1"/>',
  search: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 5 5"/>',
  coffee: '<path d="M3 9h14v5a5 5 0 0 1-5 5H8a5 5 0 0 1-5-5zm14 0h1.5a3 3 0 0 1 0 6h-1.6M3 22h16M6 3v2m4-3v3m4-2v2"/>',
  tomato: '<path d="M7.5 6.7c-3 .6-5.1 2.9-5.1 6.4 0 4.5 3.8 8 9.6 8s9.6-3.5 9.6-8c0-3.5-2.1-5.8-5.1-6.4"/><path d="M8 4.8 12 7l4-2.2m-9 5.4L12 7l5 3.2M12 7V5c0-1 .5-2 1.5-2.5M12 7v4"/>',
  cloud: '<path d="M7 18H6a4.5 4.5 0 0 1-.8-8.9A7 7 0 0 1 18.6 8a5.1 5.1 0 0 1 .4 10h-1"/><path d="m8.5 14.8 2.5 2.5 5.2-5.2"/>',
  offline: '<path d="M2 2l20 20M9.5 4.2A7 7 0 0 1 18.7 8 5 5 0 0 1 21 17M6 7 5 9a5 5 0 0 0 1 10h11"/>',
  help: '<circle cx="12" cy="12" r="9.3"/><path d="M9.3 9a2.8 2.8 0 0 1 5.5.6c0 2.4-2.8 2.5-2.8 4.2M12 17h.01"/>',
  hide: '<path d="M3 3l18 18M9 5.8A10.5 10.5 0 0 1 12 5c6.6 0 10 7 10 7a19 19 0 0 1-3.2 4.1M6 6.8A16.8 16.8 0 0 0 2 12s3.4 7 10 7c1.8 0 3.2-.4 4.5-1M9.6 9.6a3.4 3.4 0 0 0 4.8 4.8"/>',
  invite: '<circle cx="9" cy="7.5" r="3.7"/><path d="M2.5 20v-1.1a5 5 0 0 1 5-5h3a5 5 0 0 1 5 5V20M19 7v6m-3-3h6"/>',
  undo: '<path d="m8 4-5 5 5 5M3 9h11a6 6 0 0 1 0 12h-3" transform="translate(0 -1)"/>',
  reset: '<path d="M3 10a9 9 0 1 1 2.7 8.3M3 4v6h6"/>',
  flip: '<path d="M7 20V4M3 8l4-4 4 4M17 4v16m-4-4 4 4 4-4"/>',
  hash: '<path d="M10 3 6 21m12-18-4 18M4 9h17M3 15h17"/>',
  small: '<path d="M4 9h5V4m6 0v5h5M4 15h5v5m6 0v-5h5"/>',
  large: '<path d="M3 9V3h6m6 0h6v6M3 15v6h6m6 0h6v-6"/>',
  grid: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M3 14.5h18M9 9v11m6-11v11"/>',
  list: '<path d="M8 6h13M8 12h13M8 18h13M3 6h.4M3 12h.4M3 18h.4"/>',
  monitor: '<rect x="2.5" y="3.5" width="19" height="13.5" rx="2"/><path d="M12 17v4m-4 0h8"/>',
  people: '<circle cx="8.5" cy="7.5" r="3.5"/><path d="M2 20v-1.2a5 5 0 0 1 5-5h3a5 5 0 0 1 5 5V20M15.6 4.4a3.4 3.4 0 0 1 0 6.7M18 14.2a5 5 0 0 1 4 5.3"/>',
  history: '<path d="M3 11a9 9 0 1 1 2.6 7.4M3 5v6h6M12 7v5l3.5 2.2"/>',
  copy: '<rect x="8.5" y="8.5" width="12.5" height="13" rx="2"/><path d="M15 5V4a1.5 1.5 0 0 0-1.5-1.5H4A1.5 1.5 0 0 0 2.5 4v10A1.5 1.5 0 0 0 4 15.5h1"/>',
  shield: '<path d="M12 2.5 4 6v5.2c0 5.3 4.2 8.5 8 10.5 3.8-2 8-5.2 8-10.5V6z"/><path d="m8.7 12 2.1 2.2 4.6-5"/>',
  close: '<path d="M6 6l12 12M6 18 18 6"/>',
  link: '<path d="m10 13.5 4-4m-2.2-3 2-2a4.5 4.5 0 0 1 6.4 6.4l-3.1 3a4.5 4.5 0 0 1-6.3 0m1.4 3.6-2 2a4.5 4.5 0 1 1-6.4-6.4l3.1-3a4.5 4.5 0 0 1 6.3 0"/>',
  check: '<path d="m4 12 5 5L20 6"/>',
  exit: '<path d="M10 4H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h5m-1-8h12m-4-4 4 4-4 4"/>',
  arrow: '<path d="M3 12h18m-6-6 6 6-6 6"/>',
  filter: '<path d="M3 5h18l-7 8v5l-4 2v-7z"/>',
  download: '<path d="M12 3v12m-4-4 4 4 4-4M4 16v4h16v-4"/>',
}

export function icon(name) {
  return `<svg class="icon" viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">` + paths[name] + '</svg>'
}

export function fillIcons(root = document) {
  root.querySelectorAll('[data-icon]').forEach(node => {
    node.outerHTML = icon(node.dataset.icon)
  })
}
