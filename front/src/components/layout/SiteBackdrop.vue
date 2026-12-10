<template>
  <div class="ambient-scene" aria-hidden="true">
    <span class="orb orb-peach" />
    <span class="orb orb-mint" />
    <span class="orb orb-lavender" />
    <span class="grid-glow" />
    <span class="spark spark-one">✦</span>
    <span class="spark spark-two">✧</span>
    <span class="spark spark-three">✦</span>
  </div>
</template>

<style scoped>
.ambient-scene {
  position: fixed;
  inset: 0;
  z-index: -1;
  overflow: hidden;
  pointer-events: none;
  background:
    radial-gradient(circle at 12% 8%, #fff5d9 0, transparent 28%),
    radial-gradient(circle at 82% 18%, #ffe9f2 0, transparent 28%),
    linear-gradient(150deg, #faf8ff 0%, #f2f8ff 48%, #fff9f3 100%);
}
:global(.dark) .ambient-scene {
  background:
    radial-gradient(circle at 13% 8%, #33283e 0, transparent 31%),
    radial-gradient(circle at 84% 17%, #34263a 0, transparent 30%),
    linear-gradient(150deg, #171725 0%, #1a2030 52%, #211a27 100%);
}
.orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(1px);
  opacity: 0.58;
  animation: drift 16s ease-in-out infinite alternate;
}
.orb-peach {
  width: 42vw;
  height: 42vw;
  min-width: 360px;
  min-height: 360px;
  left: -15vw;
  top: -19vw;
  background: radial-gradient(circle at 35% 35%, #ffd8e5, #ffe7d0 48%, transparent 72%);
}
.orb-mint {
  width: 40vw;
  height: 40vw;
  min-width: 330px;
  min-height: 330px;
  right: -13vw;
  top: 12vh;
  background: radial-gradient(circle at 40% 35%, #d7fff2, #dcefff 48%, transparent 72%);
  animation-delay: -5s;
}
.orb-lavender {
  width: 34vw;
  height: 34vw;
  min-width: 280px;
  min-height: 280px;
  left: 36%;
  bottom: -22vw;
  background: radial-gradient(circle at 50% 45%, #eee0ff, #f6e3ed 45%, transparent 72%);
  animation-delay: -9s;
}
:global(.dark) .orb {
  opacity: 0.2;
}
.grid-glow {
  position: absolute;
  inset: 0;
  opacity: 0.22;
  background-image:
    linear-gradient(rgb(126 117 165 / 8%) 1px, transparent 1px),
    linear-gradient(90deg, rgb(126 117 165 / 8%) 1px, transparent 1px);
  background-size: 42px 42px;
  mask-image: linear-gradient(180deg, black, transparent 72%);
}
.spark {
  position: absolute;
  color: rgb(236 111 151 / 45%);
  animation: twinkle 4s ease-in-out infinite;
}
.spark-one {
  top: 17%;
  left: 31%;
  font-size: 18px;
}
.spark-two {
  top: 45%;
  right: 10%;
  color: rgb(111 202 179 / 55%);
  font-size: 25px;
  animation-delay: -1.4s;
}
.spark-three {
  bottom: 18%;
  left: 9%;
  color: rgb(165 135 214 / 38%);
  font-size: 13px;
  animation-delay: -2.6s;
}
@keyframes drift {
  to {
    transform: translate3d(4vw, 3vh, 0) scale(1.08);
  }
}
@keyframes twinkle {
  50% {
    opacity: 0.32;
    transform: scale(0.78) rotate(12deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .orb,
  .spark {
    animation: none;
  }
}
</style>
