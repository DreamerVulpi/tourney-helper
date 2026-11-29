import { useEffect } from "react";

import { useAppStore } from "../../store/useAppStore";
import { SERVICE_STATUS } from "../../utils/listStatus.js";
import { buildScoreboardWidgetState } from "../../utils/scoreboardWidgetState.js";

export function useScoreboardWidgetSync() {
  const scoreboard = useAppStore((s) => s.widgets?.scoreboard);
  const settings = useAppStore((s) => s.settings);
  const widgetBaseUrl = useAppStore((s) => s.widgetBaseUrl);
  const status = useAppStore((s) => s.statusWidgetScoreboard);

  useEffect(() => {
    if (status !== SERVICE_STATUS.RUNNING || !widgetBaseUrl) return;

    const timer = setTimeout(() => {
      fetch(`${widgetBaseUrl}/widgets/scoreboard/state`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(buildScoreboardWidgetState(scoreboard, settings)),
      }).catch((err) => {
        console.warn("[scoreboard] state sync failed:", err);
      });
    }, 100);

    return () => clearTimeout(timer);
  }, [scoreboard, settings, widgetBaseUrl, status]);
}

export default useScoreboardWidgetSync;
