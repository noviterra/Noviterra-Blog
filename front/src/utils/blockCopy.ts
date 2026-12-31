export function createCopyButton(textBlock: boolean) {
  const copy = document.createElement('button')
  copy.type = 'button'
  copy.className = 'copy-trigger'
  copy.setAttribute('aria-label', textBlock ? '复制这段文本' : '复制这段代码')
  copy.textContent = '复制'
  return copy
}

async function copyText(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // 剪贴板 API 不可用时退回 execCommand
  }
  const area = document.createElement('textarea')
  area.value = text
  area.setAttribute('readonly', '')
  area.style.position = 'fixed'
  area.style.opacity = '0'
  document.body.appendChild(area)
  area.select()
  try {
    return document.execCommand('copy')
  } catch {
    return false
  } finally {
    area.remove()
  }
}

export async function copyBlock(button: HTMLButtonElement, text: string) {
  const ok = await copyText(text)
  button.textContent = ok ? '已复制' : '复制失败'
  button.classList.toggle('copied', ok)
  window.setTimeout(() => {
    button.textContent = '复制'
    button.classList.remove('copied')
  }, 1600)
}
