import { useLayoutEffect, type RefObject } from 'react';

// 入力に合わせて textarea の高さを伸ばす
export function useAutosize(ref: RefObject<HTMLTextAreaElement | null>, value: string, maxHeight = 360) {
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = `${Math.min(el.scrollHeight, maxHeight)}px`;
    el.style.overflowY = el.scrollHeight > maxHeight ? 'auto' : 'hidden';
  }, [ref, value, maxHeight]);
}
