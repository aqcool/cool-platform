<template>
  <div aria-hidden="true" class="aurora-warm pointer-events-none absolute inset-0 z-0 overflow-hidden">
    <div class="aurora-layer aurora-layer-1" />
    <div class="aurora-layer aurora-layer-2" />
  </div>
</template>

<style scoped>
.aurora-warm {
  mask-image: radial-gradient(ellipse 85% 75% at 50% 25%, black 15%, transparent 82%);
  -webkit-mask-image: radial-gradient(ellipse 85% 75% at 50% 25%, black 15%, transparent 82%);
}

.aurora-layer {
  position: absolute;
  inset: -40% -25%;
  filter: blur(56px);
  will-change: transform;
}

.aurora-layer-1 {
  background: repeating-linear-gradient(
    112deg,
    transparent 0%,
    rgba(180, 83, 9, 0.08) 12%,
    rgba(217, 119, 6, 0.12) 22%,
    rgba(239, 228, 212, 0.35) 34%,
    transparent 48%
  );
  background-size: 260% 260%;
  animation: aurora-drift-1 22s ease-in-out infinite alternate;
}

.aurora-layer-2 {
  background: radial-gradient(
      ellipse 46% 38% at 72% 32%,
      rgba(217, 119, 6, 0.13),
      transparent 70%
    ),
    radial-gradient(ellipse 40% 34% at 24% 44%, rgba(180, 83, 9, 0.09), transparent 72%);
  animation: aurora-drift-2 18s ease-in-out infinite alternate;
}

:global(.dark) .aurora-layer-1 {
  background: repeating-linear-gradient(
    112deg,
    transparent 0%,
    rgba(245, 158, 11, 0.11) 14%,
    rgba(180, 83, 9, 0.15) 26%,
    rgba(120, 53, 15, 0.18) 38%,
    transparent 52%
  );
}

:global(.dark) .aurora-layer-2 {
  background: radial-gradient(
      ellipse 48% 38% at 72% 30%,
      rgba(245, 158, 11, 0.16),
      transparent 70%
    ),
    radial-gradient(ellipse 42% 34% at 24% 46%, rgba(180, 83, 9, 0.12), transparent 72%);
}

@keyframes aurora-drift-1 {
  0% {
    transform: translate3d(-4%, -2%, 0) rotate(-1deg);
  }
  100% {
    transform: translate3d(5%, 3%, 0) rotate(2deg);
  }
}

@keyframes aurora-drift-2 {
  0% {
    transform: translate3d(3%, -3%, 0) scale(1);
  }
  100% {
    transform: translate3d(-4%, 2%, 0) scale(1.08);
  }
}

@media (prefers-reduced-motion: reduce) {
  .aurora-layer {
    animation: none;
  }
}
</style>
