import { useEffect, useState } from 'react';

// 今の時刻（ミリ秒）。相対時刻（「3分前」など）を描き直すため、1 分ごとに更新する
export function useNow() {
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 60 * 1000);
    return () => window.clearInterval(timer);
  }, []);

  return [now, setNow] as const;
}
