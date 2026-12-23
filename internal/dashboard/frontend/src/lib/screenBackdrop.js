import { useEffect, useState } from 'react';

const BACKDROP_PX = 40;
const BACKDROP_DIM = 0.68;
const made = new Map();

// The backdrop is blurred once into a tiny image the browser stretches: a CSS blur under a playing clip is
// redone by the compositor on every frame, which on integrated GPUs costs more than the clip itself.
function blurredBackdrop(url) {
  if (!made.has(url)) {
    made.set(url, new Promise((resolve) => {
      const img = new Image();
      img.crossOrigin = 'anonymous';
      img.onload = () => {
        const canvas = document.createElement('canvas');
        canvas.width = BACKDROP_PX;
        canvas.height = Math.max(1, Math.round((BACKDROP_PX * img.height) / Math.max(1, img.width)));
        const g = canvas.getContext('2d');
        g.filter = 'blur(1px) saturate(0.7)';
        g.drawImage(img, 0, 0, canvas.width, canvas.height);
        g.filter = 'none';
        g.fillStyle = `rgba(0, 0, 0, ${BACKDROP_DIM})`;
        g.fillRect(0, 0, canvas.width, canvas.height);
        try {
          resolve(`url("${canvas.toDataURL()}")`);
        } catch {
          resolve('');
        }
      };
      img.onerror = () => resolve('');
      img.src = url;
    }));
  }
  return made.get(url);
}

export function useScreenBackdrop(url) {
  const [backdrop, setBackdrop] = useState('');
  useEffect(() => {
    if (!url) { setBackdrop(''); return undefined; }
    let live = true;
    blurredBackdrop(url).then((value) => { if (live) setBackdrop(value); });
    return () => { live = false; };
  }, [url]);
  return backdrop;
}
