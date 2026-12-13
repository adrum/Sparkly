import type { SVGAttributes } from 'react';

/** The sparkle from Sparkley's app icon. */
export default function AppLogoIcon(props: SVGAttributes<SVGElement>) {
  return (
    <svg
      {...props}
      viewBox="164 164 696 696"
      xmlns="http://www.w3.org/2000/svg"
    >
      <path
        d="M512 194 L554 470 L830 512 L554 554 L512 830 L470 554 L194 512 L470 470Z"
        strokeWidth="10"
        strokeLinejoin="round"
        stroke="currentColor"
      />
    </svg>
  );
}
