import React, { useMemo, useState } from "react";
import { useAppStore } from "../../store/useAppStore";
import PlatformChip from "./PlatformChip.jsx";
import ParticipantContactsPopover from "./ParticipantContactsPopover.jsx";

const normalizePlatform = (value) =>
  String(value ?? "")
    .trim()
    .toLowerCase()
    .replace(/[.\s_-]/g, "");

const resolveDeclineActor = (actor) => {
  if (!actor) return null;

  const platform = actor.platform ?? actor.declinerPlatform ?? "";
  const platformId = actor.platformId ?? actor.declinerPlatformId ?? "";
  const nickname = actor.nickname ?? actor.declinerNickname ?? "";

  if (!platform && !platformId && !nickname) {
    return null;
  }

  return { platform, platformId, nickname };
};

export const DeclineActorButton = ({
  actor,
  locale,
  themeClasses,
  className = "",
}) => {
  const theme = useAppStore((state) => state.theme);
  const [anchorRect, setAnchorRect] = useState(null);
  const resolved = resolveDeclineActor(actor);

  const accounts = useMemo(() => {
    if (!resolved) return [];
    return [
      {
        platform_name: resolved.platform,
        platform_id: resolved.platformId,
        platform_login: resolved.nickname,
        contact_data: resolved.nickname,
      },
    ];
  }, [resolved?.platform, resolved?.platformId, resolved?.nickname]);

  if (!resolved) return null;

  const key = normalizePlatform(resolved.platform);
  const group = key === "discord" || key === "telegram" ? "messenger" : "tournament";
  const label = [resolved.platform, resolved.nickname, resolved.platformId]
    .filter(Boolean)
    .join(" ");

  return (
    <>
      <button
        type="button"
        aria-label={label}
        title={label}
        aria-expanded={Boolean(anchorRect)}
        onClick={(event) => {
          event.stopPropagation();
          const rect = event.currentTarget.getBoundingClientRect();
          setAnchorRect((prev) => (prev ? null : rect));
        }}
        className={`shrink-0 rounded-md transition hover:opacity-80 ${className}`}
      >
        <PlatformChip platform={resolved.platform} kind="delivery" iconOnly />
      </button>

      <ParticipantContactsPopover
        anchorRect={anchorRect}
        accounts={accounts}
        group={group}
        onClose={() => setAnchorRect(null)}
        theme={theme}
        themeClasses={themeClasses}
        locale={locale}
        showPlatformId
      />
    </>
  );
};

export default DeclineActorButton;
