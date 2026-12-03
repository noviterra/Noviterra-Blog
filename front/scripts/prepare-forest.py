"""Regenerate the decorative forest WebPs offline (Pillow, NumPy, SciPy)."""

from pathlib import Path

import numpy as np
from PIL import Image
from scipy.fft import fftfreq, irfft2, rfft2, rfftfreq
from scipy.ndimage import gaussian_filter, sobel

FRONT = Path(__file__).resolve().parents[1]
SOURCE = FRONT.parent / "static/station/default-hd-3072.webp"
OUTPUT = FRONT / "public/images"


def channel(array):
    return Image.fromarray(np.clip(np.rint(array), 0, 255).astype(np.uint8))


def restore_lightness(image):
    """Regularized deconvolution with an edge mask to avoid enhancing noise in flat areas."""
    lightness = np.asarray(image, dtype=np.float32)
    pad = 24
    padded = np.pad(lightness, pad, mode="reflect")
    frequencies = (
        fftfreq(padded.shape[0]).astype(np.float32)[:, None] ** 2
        + rfftfreq(padded.shape[1]).astype(np.float32)[None, :] ** 2
    )
    transfer = np.exp(-2 * np.pi**2 * 1.45**2 * frequencies)
    # Limit inversion at high frequencies so it does not amplify compression artifacts.
    gain = transfer / (transfer**2 + 0.048 * (frequencies / 0.13) ** 2)
    recovered = irfft2(rfft2(padded, workers=4) * gain, s=padded.shape, workers=4)
    delta = np.clip(recovered[pad:-pad, pad:-pad] - lightness, -26, 26)
    edge = np.hypot(sobel(lightness, axis=0), sobel(lightness, axis=1)) / 8
    mask = np.clip((gaussian_filter(edge, 0.7) - 1.2) / 4, 0, 1)
    highlight = np.clip((254 - lightness) / 18, 0, 1)
    shadow = np.clip((lightness - 7) / 21, 0, 1)
    restored = lightness + delta * mask * highlight * shadow
    # A gentle shadow lift reveals bark without flattening the daylight.
    return channel(np.interp(restored, [0, 17, 41, 84, 150, 215, 255], [0, 20, 49, 92, 154, 218, 255]))


def save_variant(name, original, size, quality):
    # Derive every size from the restored master, never from a previously compressed WebP.
    pixels = original if original.size == size else original.resize(size, Image.Resampling.LANCZOS)
    path = OUTPUT / f"{name}.webp"
    pixels.save(path, "WEBP", quality=quality, method=6)
    print(f"{path.name}: {size[0]} x {size[1]}, {path.stat().st_size / 1024:.0f} KiB", flush=True)


def main():
    with Image.open(SOURCE) as source:
        y, cb, cr = source.convert("YCbCr").split()
    lightness = np.asarray(y, dtype=np.float32)
    warmth = np.clip((lightness - 110) / 110, 0, 1)
    # Warm sunlit greens and keep blue shadows, without shifting the whole picture.
    master = Image.merge(
        "YCbCr",
        (
            restore_lightness(y),
            channel(np.asarray(cb, dtype=np.float32) - 2 * warmth),
            channel(np.asarray(cr, dtype=np.float32) + 1.6 * warmth),
        ),
    ).convert("RGB")
    portrait_width = master.height * 2 // 3
    left = round((master.width - portrait_width) * 0.53)
    portrait = master.crop((left, 0, left + portrait_width, master.height))
    for size, quality in [(960, 85), (1600, 87), (2304, 89), (3072, 91), (4096, 90)]:
        save_variant(f"forest-clear-{size}", master, (size, size), quality)
    for width, quality in [(640, 85), (1280, 87), (2048, 90)]:
        save_variant(f"forest-clear-portrait-{width}", portrait, (width, width * 3 // 2), quality)


if __name__ == "__main__":
    main()
