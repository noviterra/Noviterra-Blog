<script setup lang="ts">
import { ArrowDown, Asterisk } from '@lucide/vue'
</script>

<template>
  <section class="intro" aria-labelledby="intro-title">
    <div class="intro-shade" aria-hidden="true" />
    <div class="intro-frame" aria-hidden="true" />
    <div class="intro-inner">
      <div class="greeting-drift">
        <div class="greeting">
          <span class="intro-kicker"
            ><Asterisk :size="16" aria-hidden="true" /> NOVITERRA <span /> FIELD NOTES</span
          >
          <h1 id="intro-title">
            你好，<br /><em><span>欢迎走进</span><span>这片森林。</span></em>
          </h1>
          <p>
            把脚步放慢一点。这里有山风、代码，<br class="wide-break" />
            还有值得写下来的小日子。
          </p>
        </div>
      </div>
      <span class="intro-index" aria-hidden="true"><i /> 01 / 林间来信</span>
      <RouterLink class="scroll-link" :to="{ name: 'home', hash: '#main-content' }">
        <span class="down-disc"><ArrowDown :size="19" aria-hidden="true" /></span
        ><span>沿着小径往下走<small>SCROLL TO EXPLORE</small></span>
      </RouterLink>
      <span class="intro-credit">一封寄给旅人的信 <span aria-hidden="true">✦</span></span>
    </div>
  </section>
</template>

<style scoped>
.intro {
  --inset: clamp(20px, 4.2vw, 80px);
  min-height: calc(100svh - 68px);
  position: relative;
  isolation: isolate;
  overflow: clip;
  color: #f4f8ff;
  display: grid;
  background:
    linear-gradient(90deg, rgb(12 27 48 / 76%), rgb(20 42 69 / 42%) 48%, rgb(32 63 93 / 28%)),
    url('/static/station/default.jpg') center / cover no-repeat;
}
.intro-shade {
  position: absolute;
  inset: 0;
  z-index: -1;
  mask-image: linear-gradient(black 72%, transparent 100%);
  background:
    radial-gradient(ellipse at 23% 48%, #17272fa1, #17272f52 41%, transparent 69%),
    linear-gradient(0deg, #18263066, transparent 30%);
}
.intro-frame {
  pointer-events: none;
  position: absolute;
  inset: 24px var(--inset) 26px;
  border: 1px solid rgb(218 234 255 / 38%);
  border-radius: 3px;
}
.intro-inner {
  min-width: 0;
  display: grid;
  align-content: center;
  padding: 100px calc(var(--inset) + clamp(25px, 4.3vw, 84px)) 130px;
}
.greeting-drift {
  transform: translate3d(0, var(--greeting-shift, 0px), 0);
  opacity: var(--greeting-fade, 1);
}
.greeting {
  text-shadow: 0 2px 26px #15222ccb;
}
.greeting > * {
  animation: welcome 1.05s cubic-bezier(0.22, 0.7, 0.28, 1) both;
}
.greeting h1 {
  animation-delay: 0.11s;
}
.greeting p {
  animation-delay: 0.21s;
}
.intro-kicker {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
  font-weight: 650;
  letter-spacing: 0.25em;
}
.intro-kicker > span {
  width: 20px;
  height: 1px;
  background: rgb(217 232 255 / 68%);
}
h1 {
  margin: 25px 0 24px;
  font-family: var(--font-display);
  font-size: clamp(49px, 5.25vw, 94px);
  line-height: 1.16;
  font-weight: 700;
  letter-spacing: -0.04em;
}
h1 em {
  font-style: normal;
  color: #e4efff;
}
h1 em span {
  display: inline-block;
}
.greeting p {
  margin: 0;
  font-size: clamp(16px, 1.45vw, 22px);
  line-height: 1.9;
  letter-spacing: 0.025em;
}
.intro-index,
.intro-credit {
  position: absolute;
  font-size: 12px;
  letter-spacing: 0.14em;
}
.intro-index {
  display: flex;
  align-items: center;
  gap: 9px;
  top: 43px;
  padding: 5px 9px;
  border-radius: 20px;
  background: #182b38b8;
  right: calc(var(--inset) + 24px);
}
.intro-index i {
  width: 6px;
  height: 6px;
  background: #a9c9ff;
  border-radius: 50%;
  box-shadow: 0 0 10px #cfe4ff;
}
.intro-credit {
  bottom: 51px;
  right: calc(var(--inset) + 24px);
  text-shadow: 0 2px 10px #20323c;
}
.intro-credit span {
  margin-left: 8px;
  color: #d7e6ff;
}
.scroll-link {
  position: absolute;
  bottom: 49px;
  left: calc(var(--inset) + 24px);
  display: inline-flex;
  gap: 13px;
  align-items: center;
  font-weight: 650;
  font-size: 14px;
  text-shadow: 0 1px 8px #142130;
}
.scroll-link small {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  letter-spacing: 0.18em;
}
.down-disc {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border: 1px solid rgb(218 234 255 / 48%);
  border-radius: 50%;
  background: #26374677;
  transition: background 0.25s;
}
.scroll-link:hover .down-disc {
  background: #263746d9;
}
@keyframes welcome {
  from {
    opacity: 0;
    transform: translateY(18px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
@media (max-width: 739px) {
  .intro {
    min-height: calc(100svh - 62px);
  }
  .intro-inner {
    padding: 104px calc(var(--inset) + 18px) 112px;
  }
  .intro-shade {
    background:
      radial-gradient(ellipse at 33% 48%, #182833a1, #18283345 52%, transparent 93%),
      linear-gradient(0deg, #17293280, transparent 25%);
  }
  .intro-frame {
    inset-block: 16px;
  }
  .intro-index {
    top: 35px;
    right: calc(var(--inset) + 14px);
  }
  h1 {
    font-size: clamp(36px, 10.6vw, 59px);
    letter-spacing: -0.045em;
  }
  .intro-kicker {
    font-size: 12px;
    letter-spacing: 0.17em;
  }
  .wide-break,
  .intro-credit {
    display: none;
  }
  .scroll-link {
    left: calc(var(--inset) + 15px);
    bottom: 34px;
  }
}
</style>
