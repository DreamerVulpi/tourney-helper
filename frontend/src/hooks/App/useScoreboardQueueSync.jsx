import { useEffect, useRef } from "react";

import { useAppStore } from "../../store/useAppStore";
import {
  EditElectronicQueueEntry,
  GetElectronicQueueEntries,
  GetElectronicQueueLobbyData,
  UpdateElectronicQueueLobbyCurrent,
} from "../../../wailsjs/go/application/App.js";

const toPoints = (value) => {
  const parsed = Number(String(value ?? "").trim().replace(",", "."));
  return Number.isFinite(parsed) ? Math.max(0, Math.round(parsed)) : 0;
};

const toSide = (tag, name, points) => ({
  teamTag: String(tag ?? ""),
  name: String(name ?? ""),
  points: toPoints(points),
});

const sidePoints = (side) => Math.max(0, Math.round(Number(side?.points) || 0));

const sideMatches = (side, target) =>
  String(side?.teamTag ?? "") === target.teamTag &&
  String(side?.name ?? "") === target.name &&
  sidePoints(side) === target.points;

const formatMatches = (value, target) =>
  String(value ?? "").trim() === String(target ?? "").trim();

const readSource = async (mode) => {
  if (mode === "matchmaking") {
    const data = await GetElectronicQueueLobbyData();
    const current = data?.current;
    if (!current?.player1 && !current?.player2) return null;

    return {
      kind: "lobby",
      current,
      target: {
        format: String(current?.format ?? "").trim(),
        P1: toSide(
          current.player1?.tag,
          current.player1?.name,
          current.boutWins1,
        ),
        P2: toSide(
          current.player2?.tag,
          current.player2?.name,
          current.boutWins2,
        ),
      },
    };
  }

  const entries = await GetElectronicQueueEntries(mode);
  const entry = (Array.isArray(entries) ? entries : [])
    .filter((item) => item?.broadcast)
    .sort(
      (a, b) =>
        (Number(a.position) || 0) - (Number(b.position) || 0) ||
        Number(a.id) - Number(b.id),
    )[0];
  if (!entry) return null;

  return {
    kind: "entry",
    mode,
    entry,
    target: {
      format: String(entry.format ?? "").trim(),
      P1: toSide(entry.teamTag1, entry.participantName1, entry.result1),
      P2: toSide(entry.teamTag2, entry.participantName2, entry.result2),
    },
  };
};

const lobbyRoundLength = (current) =>
  Math.max(
    1,
    Number(current?.rounds1?.length) ||
      Number(current?.rounds2?.length) ||
      Number(current?.bouts?.[0]?.rounds1?.length) ||
      5,
  );

const winningBout = (side, length) => ({
  rounds1: Array.from({ length }, () => (side === 1 ? 1 : 0)),
  rounds2: Array.from({ length }, () => (side === 2 ? 1 : 0)),
  winner: side,
});

const buildLobbyCurrentWithWins = (current, points1, points2, format) => {
  const length = lobbyRoundLength(current);
  const bouts = Array.isArray(current?.bouts)
    ? current.bouts.map((bout) => ({
        ...bout,
        rounds1: Array.isArray(bout?.rounds1) ? [...bout.rounds1] : [],
        rounds2: Array.isArray(bout?.rounds2) ? [...bout.rounds2] : [],
      }))
    : [];

  const countWins = (side) =>
    bouts.filter((bout) => Number(bout?.winner) === side).length;

  const trimWins = (side, desired) => {
    for (
      let index = bouts.length - 1;
      index >= 0 && countWins(side) > desired;
      index -= 1
    ) {
      if (Number(bouts[index]?.winner) === side) {
        bouts.splice(index, 1);
      }
    }
  };

  trimWins(1, points1);
  trimWins(2, points2);

  for (let index = countWins(1); index < points1; index += 1) {
    bouts.push(winningBout(1, length));
  }
  for (let index = countWins(2); index < points2; index += 1) {
    bouts.push(winningBout(2, length));
  }

  return {
    ...current,
    format,
    bouts,
    boutWins1: points1,
    boutWins2: points2,
    currentBout: bouts.length,
    rounds1: Array.from({ length }, () => 0),
    rounds2: Array.from({ length }, () => 0),
    status: "in_progress",
  };
};

const swapLobbyBoutSides = (bout) => ({
  rounds1: Array.isArray(bout?.rounds2) ? [...bout.rounds2] : [],
  rounds2: Array.isArray(bout?.rounds1) ? [...bout.rounds1] : [],
  winner:
    Number(bout?.winner) === 1
      ? 2
      : Number(bout?.winner) === 2
        ? 1
        : 0,
});

const swapLobbyCurrentSides = (current, points1, points2, format) => {
  const swapped = {
    ...current,
    format,
    player1: current?.player2 ?? null,
    player2: current?.player1 ?? null,
    rounds1: Array.isArray(current?.rounds2) ? [...current.rounds2] : [],
    rounds2: Array.isArray(current?.rounds1) ? [...current.rounds1] : [],
    bouts: Array.isArray(current?.bouts)
      ? current.bouts.map(swapLobbyBoutSides)
      : [],
    boutWins1: Math.max(0, Number(current?.boutWins2) || 0),
    boutWins2: Math.max(0, Number(current?.boutWins1) || 0),
    result1: String(current?.result2 ?? "").trim() || "0",
    result2: String(current?.result1 ?? "").trim() || "0",
  };

  if (
    swapped.boutWins1 !== points1 ||
    swapped.boutWins2 !== points2
  ) {
    return buildLobbyCurrentWithWins(swapped, points1, points2, format);
  }

  return swapped;
};

const writeSwap = async (source, points1, points2, format) => {
  if (source.kind === "lobby") {
    await UpdateElectronicQueueLobbyCurrent(
      swapLobbyCurrentSides(source.current, points1, points2, format),
    );
    return;
  }

  const entry = source.entry;
  await EditElectronicQueueEntry(source.mode, {
    ...entry,
    format,
    teamTag1: entry.teamTag2,
    participantName1: entry.participantName2,
    teamTag2: entry.teamTag1,
    participantName2: entry.participantName1,
    result1: String(points1),
    result2: String(points2),
  });
};

const scoreboardMatchesTarget = (scoreboard, target) =>
  formatMatches(scoreboard?.format, target.format) &&
  sideMatches(scoreboard?.P1, target.P1) &&
  sideMatches(scoreboard?.P2, target.P2);

const sideIdentityMatches = (side, target) =>
  String(side?.teamTag ?? "") === target.teamTag &&
  String(side?.name ?? "") === target.name;

const isQueueSideSwap = (target, previous) =>
  sideIdentityMatches(target.P1, previous.P2) &&
  sideIdentityMatches(target.P2, previous.P1) &&
  !(
    sideIdentityMatches(target.P1, previous.P1) &&
    sideIdentityMatches(target.P2, previous.P2)
  );

const applyQueueSwapToScoreboard = (scoreboard, target) => {
  const patch = swapScoreboardSides(scoreboard);
  if (!patch) return null;

  return {
    P1: {
      ...patch.P1,
      teamTag: target.P1.teamTag,
      name: target.P1.name,
      points: target.P1.points,
    },
    P2: {
      ...patch.P2,
      teamTag: target.P2.teamTag,
      name: target.P2.name,
      points: target.P2.points,
    },
  };
};

const swapScoreboardSides = (scoreboard) => {
  const p1 = scoreboard?.P1 ?? {};
  const p2 = scoreboard?.P2 ?? {};
  const mirrorScoreOffset = (side) => ({
    ...side,
    scoreOffsetX: -(Number(side?.scoreOffsetX) || 0),
  });
  const nextP1 = mirrorScoreOffset(p2);
  const nextP2 = mirrorScoreOffset(p1);

  if (scoreboard?.plateMode === "custom") {
    nextP1.plateImage = p1?.plateImage ?? "";
    nextP2.plateImage = p2?.plateImage ?? "";
  }

  return { P1: nextP1, P2: nextP2 };
};

const writePoints = async (
  source,
  points1,
  points2,
  format,
  resultsChanged,
) => {
  if (source.kind === "lobby") {
    await UpdateElectronicQueueLobbyCurrent(
      resultsChanged
        ? buildLobbyCurrentWithWins(
            source.current,
            points1,
            points2,
            format,
          )
        : { ...source.current, format },
    );
    return;
  }

  await EditElectronicQueueEntry(source.mode, {
    ...source.entry,
    format,
    result1: String(points1),
    result2: String(points2),
    ...(resultsChanged ? { status: "in_progress" } : {}),
  });
};

export function useScoreboardQueueSync({
  enabled,
  updateConfig,
}) {
  const eqMode = useAppStore(
    (s) => s.widgets?.electronicQueue?.mode || "online",
  );
  const activeScoreboardSlot = useAppStore(
    (s) => s.widgets?.activeScoreboardSlot ?? 0,
  );
  const lastQueueRef = useRef(null);
  const initializedRef = useRef(false);
  const lastSwapSeqRef = useRef(0);

  useEffect(() => {
    if (!enabled || eqMode === "trial") {
      return;
    }

    let cancelled = false;
    let busy = false;

    lastQueueRef.current = null;
    initializedRef.current = false;
    lastSwapSeqRef.current =
      Number(useAppStore.getState().widgets?.scoreboard?.swapSidesSeq) || 0;

    const sync = async () => {
      if (busy) return;
      busy = true;

      try {
        const source = await readSource(eqMode);
        if (cancelled) return;

        if (!source) {
          lastQueueRef.current = null;
          initializedRef.current = false;
          return;
        }

        const { target } = source;
        const scoreboard = useAppStore.getState().widgets?.scoreboard;
        const current1 = sidePoints(scoreboard?.P1);
        const current2 = sidePoints(scoreboard?.P2);
        const currentFormat = String(scoreboard?.format ?? "").trim();
        const previous = lastQueueRef.current;
        const swapSeq = Number(scoreboard?.swapSidesSeq) || 0;
        const swapDelta = swapSeq - lastSwapSeqRef.current;

        if (initializedRef.current && previous) {
          const queueChanged =
            !formatMatches(target.format, previous.format) ||
            !sideMatches(target.P1, previous.P1) ||
            !sideMatches(target.P2, previous.P2);

          if (queueChanged) {
            lastSwapSeqRef.current = swapSeq;
            lastQueueRef.current = target;

            if (!scoreboardMatchesTarget(scoreboard, target)) {
              if (isQueueSideSwap(target, previous)) {
                const patch = applyQueueSwapToScoreboard(scoreboard, target);
                if (patch) {
                  updateConfig("widgets", { scoreboard: patch });
                }
              } else {
                updateConfig("widgets", { scoreboard: target });
              }
            }
            return;
          }
        }

        if (swapDelta > 0) {
          if (swapDelta % 2 === 1) {
            await writeSwap(source, current1, current2, currentFormat);
            if (cancelled) return;

            lastSwapSeqRef.current = swapSeq;
            lastQueueRef.current = {
              format: currentFormat,
              P1: { ...target.P2, points: current1 },
              P2: { ...target.P1, points: current2 },
            };
            initializedRef.current = true;
            return;
          }

          lastSwapSeqRef.current = swapSeq;
        }

        if (!initializedRef.current || !previous) {
          initializedRef.current = true;
          lastQueueRef.current = target;

          if (
            !formatMatches(scoreboard?.format, target.format) ||
            !sideMatches(scoreboard?.P1, target.P1) ||
            !sideMatches(scoreboard?.P2, target.P2)
          ) {
            updateConfig("widgets", { scoreboard: target });
          }
          return;
        }

        const scoreboardChanged =
          current1 !== previous.P1.points ||
          current2 !== previous.P2.points;
        const formatChanged = !formatMatches(
          currentFormat,
          previous.format,
        );

        if (scoreboardChanged || formatChanged) {
          await writePoints(
            source,
            current1,
            current2,
            currentFormat,
            scoreboardChanged,
          );
          if (cancelled) return;

          const merged = {
            format: currentFormat,
            P1: { ...target.P1, points: current1 },
            P2: { ...target.P2, points: current2 },
          };
          lastQueueRef.current = merged;

          const latest = useAppStore.getState().widgets?.scoreboard;
          if (
            !formatMatches(latest?.format, merged.format) ||
            !sideMatches(latest?.P1, merged.P1) ||
            !sideMatches(latest?.P2, merged.P2)
          ) {
            updateConfig("widgets", { scoreboard: merged });
          }
          return;
        }

        lastQueueRef.current = target;
        if (
          !formatMatches(scoreboard?.format, target.format) ||
          !sideMatches(scoreboard?.P1, target.P1) ||
          !sideMatches(scoreboard?.P2, target.P2)
        ) {
          updateConfig("widgets", { scoreboard: target });
        }
      } catch (err) {
        console.error("[scoreboard] queue sync failed:", err);
      } finally {
        busy = false;
      }
    };

    sync();
    const timer = setInterval(sync, 1000);

    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [enabled, eqMode, activeScoreboardSlot, updateConfig]);
}

export default useScoreboardQueueSync;
