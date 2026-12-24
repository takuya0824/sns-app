import { useEffect, useState } from 'react';

// 選んだファイルのプレビューの URL（blob:）。ファイルを替えたときと、画面を離れたときに解放する。
// effect の中で作るので、StrictMode で effect が 2 回動いても、解放した URL を使わない
export function useObjectUrl(file: File | null) {
  const [url, setUrl] = useState('');

  useEffect(() => {
    if (!file) return;
    const objectUrl = URL.createObjectURL(file);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [file]);

  return file ? url : '';
}
