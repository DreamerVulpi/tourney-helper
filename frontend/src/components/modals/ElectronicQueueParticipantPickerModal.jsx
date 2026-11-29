import React, {
  useCallback,
  useEffect,
  useRef,
  useState,
} from "react";
import { Search, User, UserSearch } from "lucide-react";

import { Modal } from "./Modal.jsx";
import { GetParticipants } from "../../../wailsjs/go/application/App.js";
import { useAppStore } from "../../store/useAppStore";

const PAGE_SIZE = 20;

const participantName = (player) =>
  String(
    player?.gameNickname ||
      player?.nickname ||
      player?.messengerLogin ||
      "",
  ).trim();

const participantDetails = (player, locale) =>
  [
    player?.gameId && player.gameId !== "N/D"
      ? `${locale.PickParticipantIdLabel}: ${player.gameId}`
      : "",
    player?.region && player.region !== "N/D" ? player.region : "",
    Number(player?.rating) > 0
      ? `${locale.PickParticipantRatingLabel}: ${player.rating}`
      : "",
  ]
    .filter(Boolean)
    .join(" · ");

const ElectronicQueueParticipantPickerModal = ({
  isOpen,
  onClose,
  onSelect,
  locale,
  themeClasses,
}) => {
  const selectedGame = useAppStore((s) => s.selectedGame);
  const [query, setQuery] = useState("");
  const [players, setPlayers] = useState([]);
  const [total, setTotal] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const requestIdRef = useRef(0);

  const loadPage = useCallback(
    async (offset, search, replace) => {
      const requestId = requestIdRef.current + 1;
      requestIdRef.current = requestId;
      setLoading(true);
      setError("");

      try {
        const response = await GetParticipants(
          "",
          "",
          selectedGame || "",
          PAGE_SIZE,
          offset,
          search,
        );
        if (requestId !== requestIdRef.current) return;

        const items = Array.isArray(response?.items) ? response.items : [];
        setPlayers((prev) => (replace ? items : [...prev, ...items]));
        setTotal(Number(response?.totalCount) || 0);
        setHasMore(items.length >= PAGE_SIZE);
      } catch (err) {
        if (requestId === requestIdRef.current) {
          setError(String(err?.message ?? err));
        }
      } finally {
        if (requestId === requestIdRef.current) {
          setLoading(false);
        }
      }
    },
    [selectedGame],
  );

  useEffect(() => {
    if (!isOpen) return;
    setQuery("");
    setPlayers([]);
    setTotal(0);
    setHasMore(false);
    setError("");
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;

    const search = query.trim();
    const timer = setTimeout(
      () => loadPage(0, search, true),
      search ? 350 : 0,
    );

    return () => clearTimeout(timer);
  }, [isOpen, query, loadPage]);

  const handleLoadMore = () => {
    if (loading || !hasMore) return;
    loadPage(players.length, query.trim(), false);
  };

  const footer = (
    <div className="flex items-center justify-between gap-3">
      <span className="text-[10px] font-black uppercase italic opacity-60">
        {players.length}
        {total > players.length ? ` / ${total}` : ""}
      </span>
      <button
        type="button"
        onClick={onClose}
        className={`flex h-10 items-center justify-center rounded-xl border px-5 text-[10px] font-black uppercase italic transition-colors ${themeClasses.field}`}
      >
        {locale.CancelButton}
      </button>
    </div>
  );

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={locale.PickParticipantTitle}
      icon={UserSearch}
      iconColor="blue"
      themeClasses={themeClasses}
      footer={footer}
      width="max-w-2xl"
      layer="110"
      portal
    >
      <div className="space-y-3 p-6">
        <div className="relative">
          <Search
            size={16}
            className="absolute left-4 top-1/2 -translate-y-1/2 text-slate-500"
          />
          <input
            autoFocus
            type="text"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder={locale.PickParticipantSearch}
            className={`h-11 w-full rounded-xl border pl-11 pr-4 text-[12px] font-bold outline-none focus:ring-2 focus:ring-blue-600/20 ${themeClasses.field}`}
          />
        </div>

        <div
          className={`max-h-[50vh] min-h-[12rem] overflow-y-auto overflow-x-hidden rounded-xl border custom-scrollbar ${themeClasses.section}`}
        >
          {loading && players.length === 0 ? (
            <div className="p-6 text-center text-[10px] font-black uppercase italic text-slate-500">
              {locale.FetchData}
            </div>
          ) : !loading && players.length === 0 ? (
            <div className="p-6 text-center text-[10px] font-black uppercase italic text-slate-500">
              {error || locale.PickParticipantEmpty}
            </div>
          ) : (
            players.map((player) => {
              const name = participantName(player);
              const details = participantDetails(player, locale);
              return (
                <button
                  key={player.id}
                  type="button"
                  onClick={() => onSelect(player)}
                  className={`flex w-full items-center gap-3 border-b px-3 py-2 text-left transition-colors last:border-b-0 hover:bg-blue-600/10 ${themeClasses.divider}`}
                >
                  <span
                    className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border ${themeClasses.field}`}
                  >
                    <User size={14} />
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-xs font-bold">
                      {name || "—"}
                    </span>
                    {details && (
                      <span className="block truncate text-[10px] font-bold opacity-60">
                        {details}
                      </span>
                    )}
                  </span>
                </button>
              );
            })
          )}
        </div>

        {hasMore && (
          <button
            type="button"
            onClick={handleLoadMore}
            disabled={loading}
            className={`flex h-10 w-full items-center justify-center rounded-xl border text-[10px] font-black uppercase italic transition-colors disabled:opacity-50 ${themeClasses.field}`}
          >
            {loading ? locale.FetchData : locale.PickParticipantLoadMore}
          </button>
        )}
      </div>
    </Modal>
  );
};

export default ElectronicQueueParticipantPickerModal;
