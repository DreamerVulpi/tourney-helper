import { useMemo } from "react";
import { useAppStore } from "../../store/useAppStore";

export const useClientsFromRefs = (refs) => {
  const authorizations = useAppStore((s) => s.authorizations);

  const key = Array.isArray(refs) ? refs.join("|") : "";

  return useMemo(() => {
    if (!Array.isArray(refs) || refs.length === 0) return [];

    return refs
      .map((ref) => {
        if (!ref) return null;
        const [platform, slotStr] = ref.split(":");
        const slotIndex = Number(slotStr);
        if (!platform || Number.isNaN(slotIndex)) return null;
        const client = authorizations?.[platform]?.slots?.[slotIndex];
        if (!client || client.status !== "authorized") return null;
        return { ...client, platform, slotIndex, ref };
      })
      .filter(Boolean);
  }, [key, authorizations]);
};
