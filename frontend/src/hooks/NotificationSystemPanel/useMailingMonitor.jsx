import { useEffect, useState } from "react";
import { GetMailingMonitorSnapshot } from "../../../wailsjs/go/application/App.js";

export function useMailingMonitor(enabled) {
  const [snapshot, setSnapshot] = useState(null);

  useEffect(() => {
    if (!enabled) {
      setSnapshot(null);
      return;
    }

    let mounted = true;

    const update = async () => {
      try {
        const next = await GetMailingMonitorSnapshot();
        if (mounted) setSnapshot(next);
      } catch (err) {
        console.error("[useMailingMonitor] failed:", err);
      }
    };

    update();
    const timer = setInterval(update, 1000);

    return () => {
      mounted = false;
      clearInterval(timer);
    };
  }, [enabled]);

  return snapshot;
}
