// @unocss-include
import { getColorPalette, getRgb } from '@sa/color';
import { DARK_CLASS } from '@/constants/app';
import { localStg } from '@/utils/storage';
import { toggleHtmlClass } from '@/utils/common';
import { $t } from '@/locales';

export function setupLoading() {
  const themeColor = localStg.get('themeColor') || '#646cff';
  const darkMode = localStg.get('darkMode') || false;
  const palette = getColorPalette(themeColor);

  const { r, g, b } = getRgb(themeColor);

  const primaryColor = `--primary-color: ${r} ${g} ${b}`;

  const svgCssVars = Array.from(palette.entries())
    .map(([key, value]) => `--logo-color-${key}: ${value}`)
    .join(';');

  const cssVars = `${primaryColor}; ${svgCssVars}`;

  if (darkMode) {
    toggleHtmlClass(DARK_CLASS).add();
  }

  const loadingClasses = [
    'left-0 top-0',
    'left-0 bottom-0 animate-delay-500',
    'right-0 top-0 animate-delay-1000',
    'right-0 bottom-0 animate-delay-1500'
  ];

  const dot = loadingClasses
    .map(item => {
      return `<div class="absolute w-16px h-16px bg-primary rounded-8px animate-pulse ${item}"></div>`;
    })
    .join('\n');

  const loading = `
<div class="fixed-center flex-col bg-layout" style="${cssVars}">
  <div class="w-128px h-128px">
    ${getLogoSvg()}
  </div>
  <div class="w-56px h-56px my-36px">
    <div class="relative h-full animate-spin">
      ${dot}
    </div>
  </div>
  <h2 class="text-28px font-500 text-primary">${$t('system.title')}</h2>
</div>`;

  const app = document.getElementById('app');

  if (app) {
    app.innerHTML = loading;
  }
}

function getLogoSvg() {
  const arm = 'M 0 0 L 0 -300 M 0 -176 L 82 -258 M 0 -176 L -82 -258';
  const arms = [0, 60, 120, 180, 240, 300]
    .map(deg => `<path d="${arm}"${deg ? ` transform="rotate(${deg})"` : ''} />`)
    .join('\n          ');

  return `<svg
        width="100%"
        height="100%"
        version="1.1"
        viewBox="0 0 1000 1000"
        xmlns="http://www.w3.org/2000/svg"
      >
        <defs>
          <linearGradient id="xsnowLoadingGradient" x1="0.12" y1="0.92" x2="0.88" y2="0.08">
            <stop offset="0" stop-color="var(--logo-color-700)" />
            <stop offset="1" stop-color="var(--logo-color-400)" />
          </linearGradient>
        </defs>
        <path
          d="M 500 40 L 898.4 270 L 898.4 730 L 500 960 L 101.6 730 L 101.6 270 Z"
          fill="url(#xsnowLoadingGradient)"
          stroke="url(#xsnowLoadingGradient)"
          stroke-linejoin="round"
          stroke-width="56"
        />
        <g fill="none" stroke="#fff" stroke-linecap="round" stroke-width="42" transform="translate(500 500)">
          ${arms}
        </g>
      </svg>`;
}
