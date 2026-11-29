<template>
  <div class="app-logo">
    <svg width="100%" height="100%" version="1.1" viewBox="0 0 1000 1000" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <linearGradient id="xsnowLogoGradient" x1="0.12" y1="0.92" x2="0.88" y2="0.08">
          <stop offset="0" stop-color="var(--logo-color-700)" />
          <stop offset="1" stop-color="var(--logo-color-400)" />
        </linearGradient>
      </defs>
      <path
        d="M 500 40 L 898.4 270 L 898.4 730 L 500 960 L 101.6 730 L 101.6 270 Z"
        fill="url(#xsnowLogoGradient)"
        stroke="url(#xsnowLogoGradient)"
        stroke-linejoin="round"
        stroke-width="56"
      />
      <g fill="none" stroke="#fff" stroke-linecap="round" stroke-width="42" transform="translate(500 500)">
        <path d="M 0 0 L 0 -300 M 0 -176 L 82 -258 M 0 -176 L -82 -258" />
        <path d="M 0 0 L 0 -300 M 0 -176 L 82 -258 M 0 -176 L -82 -258" transform="rotate(60)" />
        <path d="M 0 0 L 0 -300 M 0 -176 L 82 -258 M 0 -176 L -82 -258" transform="rotate(120)" />
        <path d="M 0 0 L 0 -300 M 0 -176 L 82 -258 M 0 -176 L -82 -258" transform="rotate(180)" />
        <path d="M 0 0 L 0 -300 M 0 -176 L 82 -258 M 0 -176 L -82 -258" transform="rotate(240)" />
        <path d="M 0 0 L 0 -300 M 0 -176 L 82 -258 M 0 -176 L -82 -258" transform="rotate(300)" />
      </g>
    </svg>
  </div>
</template>

<style scoped>
.app-logo {
  --logo-color-300: rgb(var(--primary-300-color));
  --logo-color-400: rgb(var(--primary-400-color));
  --logo-color-500: rgb(var(--primary-500-color));
  --logo-color-600: rgb(var(--primary-600-color));
  --logo-color-700: rgb(var(--primary-700-color));
}
</style>
