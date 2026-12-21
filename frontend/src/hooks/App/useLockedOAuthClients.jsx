import { useMemo } from "react";
import { useAppStore } from "../../store/useAppStore";
import { SERVICE_STATUS } from "../../utils/listStatus";

const isActive = (status) =>
  status === SERVICE_STATUS.RUNNING || status === SERVICE_STATUS.STARTING;

const normalizeRef = (ref) => {
  if (!ref) return "";
  const [platform, slot] = String(ref).split(":");
  if (!platform || slot === undefined || slot === "") return "";
  return `${platform}:${Number(slot)}`;
};

export function useLockedOAuthClients() {
  const settings = useAppStore((s) => s.settings);
  const statusWidgetBracket = useAppStore((s) => s.statusWidgetBracket);
  const statusNotificationSystem = useAppStore((s) => s.statusNotificationSystem);

  return useMemo(() => {
    const locked = new Set();
    const selections = settings?.integrationsSelections || {};

    if (isActive(statusWidgetBracket)) {
      const ref = normalizeRef(selections?.widgetBracket?.tourney?.[0]);
      if (ref) locked.add(ref);
    }

    if (isActive(statusNotificationSystem)) {
      const tourney = normalizeRef(selections?.notifications?.tourney?.[0]);
      if (tourney) locked.add(tourney);

      (selections?.notifications?.delivery || []).forEach((ref) => {
        const key = normalizeRef(ref);
        if (key) locked.add(key);
      });
    }

    return locked;
  }, [settings, statusWidgetBracket, statusNotificationSystem]);
}
