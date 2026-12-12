import { useState, useMemo, useEffect, useRef, useCallback } from "react";
import { createPortal } from "react-dom";
import {
  Plus,
  Search,
  SearchCheck,
  ChevronLeft,
  ChevronRight,
  LayoutGrid,
  Trophy,
  MessageCircle,
  Signal,
  ImageIcon,
  ClockFading,
  Handshake,
  UserRound,
  Users,
  Filter,
  FilterX,
  FunnelPlus,
  ShieldAlert,
  ShieldCheck,
  CheckCircle2,
  AlertTriangle,
  Trash2,
  Edit2,
  Ban,
  RotateCcw,
  Minus,
  ShieldOff,
} from "lucide-react";
import {
  AddParticipant,
  AddParticipantWithContacts,
  GetParticipantAccounts,
  GetParticipantsByTeam,
  GetParticipants,
  GetParticipantsSortedByRatingList,
  GetBanned,
  EditParticipant,
  EditParticipantStatsRating,
  AddBanToParticipant,
  DelBanFromParticipant,
  DelParticipant,
  ResetRating,
  LoadListPlayers,
  OpenImportFile,
  GetTeams,
  AddTeam,
  EditTeam,
  DeleteTeam,
  GetSentSets,
  DeleteSentSetByKey,
  ResetTeamRating,
  GetMonitoring,
} from "../../wailsjs/go/application/App.js";
import ProgressModal from "../components/modals/ProgressModal.jsx";
import ImportFileModal from "../components/ImportFileModal.jsx";
import ParticipantModal from "../components/modals/ParticipantModal.jsx";
import PanelTemplate from "../components/layout/PanelTemplate.jsx";
import ParticipantActionModal from "../components/modals/ParticipantActionModal.jsx";
import AddParticipantChoiceModal from "../components/modals/AddParticipantChoiceModal.jsx";
import TeamModal from "../components/modals/TeamModal.jsx";
import ConfirmModal from "../components/modals/ConfirmModal.jsx";
import { useGetListLogos } from "../hooks/WidgetScoreboardPanel/useGetListLogos.jsx";
import { debounce } from "../utils/debounce.jsx";
import { CopyButton } from "../components/ui/CopyButton.jsx";
import { ToggleSwitch } from "../components/ui/ToggleSwitch.jsx";
import { HotkeyHint } from "../components/ui/HotkeyHint.jsx";
import { HelpHint } from "../components/ui/HelpHint.jsx";
import { HIDDEN_MENU_STYLE, useFloatingMenu } from "../components/ui/useFloatingMenu.jsx";
import { TableHeader } from "../components/ui/TableHeader.jsx";
import { TableBody } from "../components/ui/TableBody.jsx";
import { EmptyState } from "../components/ui/EmptyState.jsx";
import PlatformChip from "../components/ui/PlatformChip.jsx";
import ParticipantContactsPopover from "../components/ui/ParticipantContactsPopover.jsx";
import { SentSetDeclineChip, SentSetStateChip, SentSetTimeChip } from "../components/ui/SentSetChips.jsx";
import { useAppStore } from "../store/useAppStore";
import { EventsOn } from "../../wailsjs/runtime/runtime.js";
import { useThemeClasses } from "../hooks/App/useThemeClasses"
import { useHotkeyAction } from "../hooks/App/useHotkeys.jsx";
import { getThemeClasses } from "../utils/themeClasses";
import { participantGameOptions } from "../utils/participantGames.js";

const GAME_OPTIONS = [
  { label: "Tekken 8", value: "Tekken8" },
  { label: "Street Fighter 6", value: "SF6" },
];

const INTEGRATION_OPTIONS = [
  { value: "startgg", label: "Start.GG" },
  { value: "challonge", label: "Challonge" },
  { value: "discord", label: "Discord" },
  { value: "telegram", label: "Telegram" },
];

const ToolbarButton = ({ icon, label, onClick, className = "" }) => (
  <button
    type="button"
    onClick={onClick}
    className={`flex min-h-11 shrink-0 items-center justify-center gap-2 rounded-xl px-4 text-[10px] font-black uppercase italic tracking-wider whitespace-nowrap transition-colors ${className}`}
  >
    {icon}
    <span>{label}</span>
  </button>
);

const IconAction = ({
  icon,
  label,
  onClick,
  disabled = false,
  sizeClass = "h-7 w-7",
  className = "",
}) => (
  <button
    type="button"
    onClick={onClick}
    disabled={disabled}
    aria-label={label}
    title={label}
    className={`flex ${sizeClass} items-center justify-center rounded-lg border transition-colors disabled:cursor-not-allowed disabled:opacity-30 ${className}`}
  >
    {icon}
  </button>
);

const hasContact = (value) =>
  Boolean(String(value ?? "").trim()) && value !== "N/D";

const hasDeclineTimestamp = (value) =>
  Boolean(value) && !String(value).startsWith("0001");

const MESSENGER_CONTACT_PLATFORMS = new Set(["discord", "telegram"]);
const CONNECTION_CONTACT_PLATFORMS = new Set(["email", "phone"]);
const TOURNAMENT_CONTACT_PLATFORMS = new Set(["startgg", "challonge"]);

const normalizeContactPlatform = (value) =>
  String(value ?? "")
    .trim()
    .toLowerCase()
    .replace(/[.\s_-]/g, "");

const CONTACT_PLATFORM_LABELS = {
  startgg: "Start.gg",
  challonge: "Challonge",
  discord: "Discord",
  telegram: "Telegram",
  email: "Email",
  phone: "Phone",
};

const formatContactGroupTooltip = (accounts, group, fallback = "N/D") => {
  return accounts
    .map((account) => {
      const platform = normalizeContactPlatform(account.platform_name);
      const label =
        CONTACT_PLATFORM_LABELS[platform] ?? account.platform_name ?? "—";
      const value =
        group === "connection"
          ? account.contact_data || account.platform_login
          : account.platform_login || account.contact_data;
      return `${label}: ${String(value ?? "").trim() || fallback}`;
    })
    .join(String.fromCharCode(10));
};

const MAX_COLUMN_TEXT_LENGTH = 15;

const truncateWithEllipsis = (value, maxLength = MAX_COLUMN_TEXT_LENGTH) => {
  const text = String(value ?? "").trim();
  if (text.length <= maxLength) return text;
  return `${text.slice(0, Math.max(0, maxLength - 3))}...`;
};

const twoLineHeader = (label) => {
  const text = String(label ?? "").trim();
  const splitAt = text.lastIndexOf(" ");
  if (splitAt <= 0) return text;
  return (
    <>
      {text.slice(0, splitAt)}
      <br />
      {text.slice(splitAt + 1)}
    </>
  );
};

const gameAbbreviation = (label) => {
  const text = String(label ?? "").trim();
  if (!text) return "";
  return text
    .split(/\s+/)
    .map((part) => {
      const letter = part.match(/[A-Za-zА-Яа-я]/)?.[0] ?? "";
      const digits = part.match(/\d+/g)?.join("") ?? "";
      return `${letter}${digits}`;
    })
    .join("")
    .toUpperCase();
};

const matchesSearchField = (value, query) =>
  String(value ?? "")
    .toLowerCase()
    .includes(String(query ?? "").toLowerCase());

const normalizeIntegrationKey = (value) =>
  String(value ?? "")
    .trim()
    .toLowerCase()
    .replace(/[.\s_-]/g, "");

const ContactIcon = ({
  icon: Icon,
  active,
  label,
  activeClass,
  onClick,
  expanded = false,
}) => (
  <button
    type="button"
    title={label}
    aria-label={label}
    aria-expanded={expanded}
    onClick={onClick}
    className={`flex h-7 w-7 items-center justify-center rounded-md border transition-colors ${
      active
        ? activeClass
        : "border-slate-500/20 bg-slate-500/5 text-slate-500 opacity-40 grayscale"
    } ${expanded ? "ring-2 ring-blue-500/40" : ""}`}
  >
    <Icon size={15} />
  </button>
);

const TemporaryTeamIcon = ({ size = 16, className = "" }) => (
  <span className={`relative inline-flex items-center justify-center ${className}`}>
    <UserRound size={size} className="shrink-0" />
    <ClockFading
      size={Math.max(8, Math.round(size * 0.55))}
      className="absolute -bottom-1 -right-1"
      strokeWidth={3}
    />
  </span>
);

const DatabasePlate = ({ locale, scoreboardLocale, updateConfig }) => {
  const theme               = useAppStore((s) => s.theme);
  const lang                = useAppStore((s) => s.lang);
  const settings            = useAppStore((s) => s.settings);
  const selectedGame        = useAppStore((s) => s.selectedGame);
  const setSelectedGame     = useAppStore((s) => s.setSelectedGame);
  const sidePanelCollapsed  = useAppStore((s) => s.sidePanelCollapsed);
  const setStatusDatabase   = useAppStore((s) => s.setStatusDatabase);
  const themeClasses = useThemeClasses(getThemeClasses);
  const { logos: logoOptions, reload: reloadLogos } = useGetListLogos();
  
  // Notes in 1 request to database
  const limit = 5;

  const [databaseMode, setDatabaseMode] = useState("players");
  const [searchQueries, setSearchQueries] = useState({
    players: "",
    teams: "",
    notifications: "",
    monitoring: "",
  });
  const [contactsPopover, setContactsPopover] = useState(null);
  const [participantContacts, setParticipantContacts] = useState({});
  const [expandedTeamId, setExpandedTeamId] = useState(null);
  const [teamMembers, setTeamMembers] = useState({});
  const [teamMembersLoading, setTeamMembersLoading] = useState({});
  const [filterMenuOpen, setFilterMenuOpen] = useState(false);
  const [gameSearch, setGameSearch] = useState("");
  const [gamePage, setGamePage] = useState(0);
  const [teamFilterSearch, setTeamFilterSearch] = useState("");
  const [teamFilterPage, setTeamFilterPage] = useState(0);
  const filterAnchorRef = useRef(null);

  const rawDatabaseFilters =
    settings?.DatabaseFilters ?? settings?.databaseFilters ?? {};
  const currentModeFilters = rawDatabaseFilters?.[databaseMode] ?? {};

  const updateCurrentModeFilters = useCallback(
    (patch) => {
      const next = {
        ...rawDatabaseFilters,
        [databaseMode]: {
          ...(rawDatabaseFilters?.[databaseMode] ?? {}),
          ...patch,
        },
      };
      updateConfig?.("settings", { DatabaseFilters: next });
    },
    [databaseMode, rawDatabaseFilters, updateConfig],
  );

  const searchQuery = searchQueries[databaseMode] ?? "";
  const updateSearchQuery = useCallback(
    (value) => {
      setSearchQueries((prev) => ({ ...prev, [databaseMode]: value }));
    },
    [databaseMode],
  );

  const activeFilter = currentModeFilters.active || "all";
  const gameFilter = currentModeFilters.game || "";
  const teamFilter = currentModeFilters.team || "";
  const teamTypeFilter = currentModeFilters.teamType || "all";
  const rawStatusFilter = currentModeFilters.status ?? 0;
  const statusFilter =
    rawStatusFilter === "declined" ? "declined" : Number(rawStatusFilter || 0);
  const integrationFilter = Array.isArray(currentModeFilters.integrations)
    ? currentModeFilters.integrations.filter((value) =>
        INTEGRATION_OPTIONS.some((option) => option.value === value),
      )
    : INTEGRATION_OPTIONS.map((option) => option.value);

  const databaseModeOptions = [
    { value: "players", label: locale.ModePlayers },
    { value: "teams", label: locale.ModeTeams },
    { value: "notifications", label: locale.ModeMailing },
    { value: "monitoring", label: locale.ModeMonitoring },
  ];
  const isPlayersMode = databaseMode === "players";
  const isTeamsMode = databaseMode === "teams";
  const isNotificationsMode = databaseMode === "notifications";
  const isMonitoringMode = databaseMode === "monitoring";
  const dbPlayersTourneySelections =
    settings?.integrationsSelections?.dbPlayers?.tourney ?? [];
  const hasStartggOAuthSelected = dbPlayersTourneySelections.some((id) =>
    String(id).startsWith("startgg:"),
  );
  const databaseModeTitle = isMonitoringMode
    ? locale.MonitoringTableTitle
    : (databaseModeOptions.find((mode) => mode.value === databaseMode)?.label ??
      locale.ModePlayers);
  const activeGameName = gameFilter || selectedGame;

  useHotkeyAction("nextMode", () => {
    const modes = databaseModeOptions.map((mode) => mode.value);
    const currentIndex = modes.indexOf(databaseMode);
    const nextMode = modes[(currentIndex + 1) % modes.length];
    if (nextMode) {
      setDatabaseMode(nextMode);
    }
  });

  useHotkeyAction("nextPlayerFilter", () => {
    if (!isPlayersMode) return;
    const filters = ["all", "rating", "banned"];
    const currentIndex = filters.indexOf(activeFilter);
    updateCurrentModeFilters({
      active: filters[(currentIndex + 1) % filters.length],
    });
  });

  useHotkeyAction("nextGame", () => {
    const games = [{ value: "", label: locale.Filters.All }, ...GAME_OPTIONS];
    const currentIndex = games.findIndex(
      (game) => game.value === gameFilter,
    );
    const next = games[(currentIndex + 1) % games.length];
    if (next) {
      updateCurrentModeFilters({ game: next.value });
      if (next.value) setSelectedGame(next.value);
    }
  });

  const nameMessengerPlatform = "Discord";
  const nameTournamentPlatform = "Startgg";

  const searchFieldOptions = useMemo(() => {
    if (isTeamsMode) {
      return [
        { value: "teamName", label: locale.TableTeamName },
        { value: "teamTag", label: locale.TableTeamTag },
      ];
    }

    if (isMonitoringMode) {
      return [
        { value: "channelLabel", label: locale.MonitoringTableChannel },
        { value: "platform", label: locale.TableDeliveryMethod },
        { value: "sent", label: locale.MonitoringTableSent },
        { value: "successRate", label: locale.MonitoringTableSuccess },
        { value: "sessionStartedAt", label: locale.MonitoringTableStartedAt },
        { value: "sessionStoppedAt", label: locale.MonitoringTableStoppedAt },
      ];
    }

    if (databaseMode === "notifications") {
      return [
        { value: "setId", label: locale.TableSetID },
        { value: "tournamentPlatform", label: locale.TableTournamentPlatform },
        { value: "deliveryMethod", label: locale.TableDeliveryMethod },
        { value: "tournamentSlug", label: locale.TableTournamentSlug },
        { value: "state", label: locale.TableSentSetState },
      ];
    }

    return [
      { value: "nickname", label: locale.Table.Nickname },
      { value: "gameId", label: locale.Table.GameID },
      { value: "region", label: locale.Table.Region },
      { value: "messenger", label: nameMessengerPlatform },
      { value: "tournament", label: nameTournamentPlatform },
    ];
  }, [databaseMode, isTeamsMode, locale, nameMessengerPlatform, nameTournamentPlatform]);

  const defaultSearchFields = searchFieldOptions.map(
    (option) => option.value,
  );
  const configuredSearchFields = Array.isArray(
    currentModeFilters.searchFields,
  )
    ? currentModeFilters.searchFields
    : [];
  const searchFields = isNotificationsMode || isMonitoringMode
    ? defaultSearchFields
    : configuredSearchFields.length > 0
      ? configuredSearchFields.filter((value) =>
          defaultSearchFields.includes(value),
        )
      : defaultSearchFields;

  const GAME_PAGE_SIZE = 3;
  const filteredGameOptions = useMemo(() => {
    const query = gameSearch.trim().toLowerCase();
    if (!query) return GAME_OPTIONS;
    return GAME_OPTIONS.filter((game) =>
      String(game.label ?? "").toLowerCase().includes(query),
    );
  }, [gameSearch]);
  const gameTotalPages = Math.max(
    1,
    Math.ceil(filteredGameOptions.length / GAME_PAGE_SIZE),
  );
  const safeGamePage = Math.min(gamePage, gameTotalPages - 1);
  const pagedGameOptions = filteredGameOptions.slice(
    safeGamePage * GAME_PAGE_SIZE,
    safeGamePage * GAME_PAGE_SIZE + GAME_PAGE_SIZE,
  );
  const selectedFilterGame = GAME_OPTIONS.find(
    (game) => game.value === gameFilter,
  );

  const filterMenuMinWidthRem = useMemo(() => {
    const labels = [
      locale.GamesLabel,
      locale.SearchFieldsLabel,
      ...GAME_OPTIONS.map((game) => game.label),
      ...searchFieldOptions.map((option) => option.label),
      locale.TableSentSetState,
      locale.TeamTypeLabel,
      ...INTEGRATION_OPTIONS.map((option) => option.label),
    ];
    const longest = labels.reduce(
      (max, label) => Math.max(max, String(label ?? "").length),
      0,
    );
    return Math.min(30, Math.max(18, Math.ceil(longest * 0.65 + 4)));
  }, [locale.GamesLabel, locale.SearchFieldsLabel, locale.TeamTypeLabel, searchFieldOptions]);

  const hasSearchFieldFilter =
    !isNotificationsMode &&
    !isMonitoringMode &&
    searchFields.length !== defaultSearchFields.length;
  const hasTeamTypeFilter =
    isTeamsMode && teamTypeFilter !== "all" && teamTypeFilter !== "";
  const hasStatusFilter =
    isNotificationsMode &&
    (statusFilter === "declined" || Number(statusFilter) > 0);
  const hasIntegrationFilter =
    isNotificationsMode &&
    integrationFilter.length !== INTEGRATION_OPTIONS.length;
  const hasAnyFilter =
    hasSearchFieldFilter ||
    Boolean(gameFilter) ||
    Boolean(teamFilter) ||
    hasTeamTypeFilter ||
    hasStatusFilter ||
    hasIntegrationFilter;
  const isSearchFieldSelected = (value) => searchFields.includes(value);

  const { menuRef: filterMenuRef, menuStyle: filterMenuStyle } = useFloatingMenu({
    anchorRef: filterAnchorRef,
    open: filterMenuOpen,
    minWidthRem: filterMenuMinWidthRem,
  });

  useEffect(() => {
    setFilterMenuOpen(false);
  }, [databaseMode]);

  useEffect(() => {
    if (!filterMenuOpen) return;

    const handler = (event) => {
      const inAnchor = filterAnchorRef.current?.contains(event.target);
      const inMenu = filterMenuRef.current?.contains(event.target);
      if (!inAnchor && !inMenu) {
        setFilterMenuOpen(false);
      }
    };

    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, [filterMenuOpen, filterMenuRef]);

  const toggleSearchField = (value) => {
    const next = searchFields.includes(value)
      ? searchFields.filter((item) => item !== value)
      : [...searchFields, value];
    updateCurrentModeFilters({ searchFields: next });
  };

  const toggleIntegration = (value) => {
    const next = integrationFilter.includes(value)
      ? integrationFilter.filter((item) => item !== value)
      : [...integrationFilter, value];
    updateCurrentModeFilters({ integrations: next });
  };

  const prepareColumns = (columns) => {
    const totalSize = columns.reduce(
      (sum, column) => sum + column.size,
      0
    );

    return columns.map((column) => ({
      ...column,
      width: `${(column.size / totalSize) * 100}%`,
    }));
  };

const normalColumns = [
  {
    key: "nickname",
    size: sidePanelCollapsed ? 0.85 : 0.55,
    header: locale.Table.Nickname,
    render: (p) => {
      const nickname = p.gameNickname || p.messengerLogin || "N/D";

      return (
        <span
          title={nickname}
          className={`font-black text-[13px] italic tracking-tight break-all block ${
            p.isBanned === "banned" ? "text-red-500" : ""
          }`}
        >
          {truncateWithEllipsis(nickname)}
        </span>
      );
    },
  },

  {
    key: "gameID",
    size: sidePanelCollapsed ? 0.75 : 0.45,
    header: locale.Table.GameID,
    render: (p) => {
      const gameId =
        p.gameId === "N/D"
          ? locale.AddButton.AddModalWindow.ListRegions.ND
          : p.gameId;

      return (
        <span title={gameId} className="font-mono text-slate-500 font-bold block">
          {truncateWithEllipsis(gameId)}
        </span>
      );
    },
  },

  {
    key: "region",
    size: sidePanelCollapsed ? 0.95 : 0.5,
    header: locale.Table.Region,
    render: (p) => (
      <span
        className={`inline-block whitespace-nowrap px-2 py-1 rounded-lg text-[9px] font-black text-left ${
          theme === "dark" ? "bg-white/5" : "bg-slate-100"
        }`}
      >
        {regionsMap[p.region] === "undefined" ||
        regionsMap[p.region] === ""
          ? locale.AddButton.AddModalWindow.ListRegions.ND
          : regionsMap[p.region]}
      </span>
    ),
  },

  {
    key: "language",
    size: 0.4,
    header: locale.Table.Language,
    tdClassName:
      "font-bold italic opacity-70 uppercase whitespace-nowrap",
    render: (p) =>
      p.locale === "N/D"
        ? locale.AddButton.AddModalWindow.ListRegions.ND
        : p.locale,
  },

  {
    key: "mmr",
    size: sidePanelCollapsed ? 0.7 : 0.4,
    header: locale.Table.Rating,
    thClassName: "text-blue-500",
    render: (p) => (
      <div className="flex items-center gap-1 whitespace-nowrap">
        <button
          onClick={() =>
            handleUpdateRating(
              p.id,
              p.gameName || activeGameName,
              Math.max(0, (p.rating || 0) - 10),
              p.gameNickname
            )
          }
          aria-label="-"
          title="-"
          className="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg border border-red-500/20 bg-red-600/10 text-red-500 transition-colors hover:bg-red-500/20"
        >
          <Minus size={11} />
        </button>

        <input
          type="number"
          value={p.rating || 0}
          min="0"
          onChange={(e) => {
            const val = parseInt(e.target.value) || 0;

            if (val >= 0) {
              handleLocalRatingChange(
                p.id,
                val,
                p.gameNickname,
                p.gameName || activeGameName
              );
            }
          }}
          className="w-8 min-w-0 bg-transparent text-center text-sm font-black italic text-blue-500 outline-none border-b border-transparent focus:border-blue-500/30 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
        />

        <button
          onClick={() =>
            handleUpdateRating(
              p.id,
              p.gameName || activeGameName,
              Math.max(0, (p.rating || 0) + 10),
              p.gameNickname
            )
          }
          aria-label="+"
          title="+"
          className="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg border border-green-600/20 bg-green-600/10 text-green-500 transition-colors hover:bg-green-600/20"
        >
          <Plus size={11} />
        </button>
      </div>
    ),
  },

  {
    key: "platforms",
    size: sidePanelCollapsed ? 0.7 : 0.45,
    header: locale.Table.Contacts,
    render: (p) => {
      const cachedAccounts = participantContacts[p.id];
      const hasCachedAccounts = Array.isArray(cachedAccounts);
      const tournamentAccounts = hasCachedAccounts
        ? cachedAccounts.filter((account) =>
            TOURNAMENT_CONTACT_PLATFORMS.has(
              normalizeContactPlatform(account.platform_name),
            ),
          )
        : [];
      const messengerAccounts = hasCachedAccounts
        ? cachedAccounts.filter((account) =>
            MESSENGER_CONTACT_PLATFORMS.has(
              normalizeContactPlatform(account.platform_name),
            ),
          )
        : [];
      const connectionAccounts = hasCachedAccounts
        ? cachedAccounts.filter((account) =>
            CONNECTION_CONTACT_PLATFORMS.has(
              normalizeContactPlatform(account.platform_name),
            ),
          )
        : [];
      const tournamentActive = hasCachedAccounts
        ? tournamentAccounts.length > 0
        : hasContact(p.tournamentPlatformLogin);
      const messengerActive = hasCachedAccounts
        ? messengerAccounts.length > 0
        : hasContact(p.messengerLogin);
      const connectionActive = hasCachedAccounts
        ? connectionAccounts.length > 0
        : hasContact(p.email) || hasContact(p.phone);
      const nd = locale.AddButton.AddModalWindow.ListRegions.ND;
      const tournamentLabel = hasCachedAccounts
        ? tournamentAccounts.length > 0
          ? formatContactGroupTooltip(tournamentAccounts, "tournament", nd)
          : `${nameTournamentPlatform}: ${nd}`
        : `${p.tournamentPlatformName || nameTournamentPlatform}: ${p.tournamentPlatformLogin || nd}`;
      const messengerLabel = hasCachedAccounts
        ? messengerAccounts.length > 0
          ? formatContactGroupTooltip(messengerAccounts, "messenger", nd)
          : `${nameMessengerPlatform}: ${nd}`
        : `${p.messengerName || nameMessengerPlatform}: ${p.messengerLogin || nd}`;
      const connectionLines = [];
      if (hasContact(p.email)) connectionLines.push(`Email: ${p.email}`);
      if (hasContact(p.phone)) connectionLines.push(`Phone: ${p.phone}`);
      const emptyConnectionLabel = [`Email: ${nd}`, `Phone: ${nd}`].join(
        String.fromCharCode(10),
      );
      const connectionLabel = hasCachedAccounts
        ? connectionAccounts.length > 0
          ? formatContactGroupTooltip(connectionAccounts, "connection", nd)
          : emptyConnectionLabel
        : connectionLines.length > 0
          ? connectionLines.join(String.fromCharCode(10))
          : emptyConnectionLabel;
      const isTournamentOpen =
        contactsPopover?.participantId === p.id &&
        contactsPopover?.group === "tournament";
      const isMessengerOpen =
        contactsPopover?.participantId === p.id &&
        contactsPopover?.group === "messenger";
      const isConnectionOpen =
        contactsPopover?.participantId === p.id &&
        contactsPopover?.group === "connection";

      return (
        <div className="flex items-center gap-1">
          <div className="flex items-center gap-1">
            <ContactIcon
              icon={Trophy}
              active={tournamentActive}
              label={tournamentLabel}
              activeClass="border-blue-500/30 bg-blue-500/10 text-blue-500"
              expanded={isTournamentOpen}
              onClick={(event) =>
                handleOpenParticipantContacts(event, p, "tournament")
              }
            />
            <ContactIcon
              icon={MessageCircle}
              active={messengerActive}
              label={messengerLabel}
              activeClass="border-purple-500/30 bg-purple-500/10 text-purple-500"
              expanded={isMessengerOpen}
              onClick={(event) =>
                handleOpenParticipantContacts(event, p, "messenger")
              }
            />
            <ContactIcon
              icon={Signal}
              active={connectionActive}
              label={connectionLabel}
              activeClass="border-emerald-500/30 bg-emerald-500/10 text-emerald-500"
              expanded={isConnectionOpen}
              onClick={(event) =>
                handleOpenParticipantContacts(event, p, "connection")
              }
            />
          </div>

          <span title={locale.Table.Management.Copy}>
            <CopyButton
              resolveText={() => getParticipantCopyText(p)}
              themeClasses={themeClasses}
              paddingClass="p-0"
              iconSize={13}
              className="h-7 w-7"
            />
          </span>
        </div>
      );
    },
  },

  {
    key: "updateDate",
    size: sidePanelCollapsed ? 0.5 : 0.35,
    header: locale.Table.UpdatedAt,
    tdClassName:
      "opacity-60 italic text-[10px] whitespace-nowrap",
    render: (p) => getRelativeTime(p.updatedAt),
  },

  {
    key: "control",
    size: sidePanelCollapsed ? 0.7 : 0.3,
    header: locale.Table.Management.Label,
    render: (p) => (
      <div className="flex items-center justify-start gap-1">
        <IconAction
          icon={<Edit2 size={13} />}
          label={locale.Table.Management.Edit}
          onClick={() => handleOpenEditModal(p)}
          className="border-blue-500/20 bg-blue-600/10 text-blue-500 hover:bg-blue-600 hover:text-white"
        />

        {p.isBanned === "banned" ? (
          <IconAction
            icon={<ShieldCheck size={13} />}
            label={locale.Table.Management.Unban}
            onClick={() => triggerParticipantAction(p, "unban")}
            className="border-green-600/20 bg-green-600/10 text-green-500 hover:bg-green-600 hover:text-white"
          />
        ) : (
          <IconAction
            icon={<Ban size={13} />}
            label={locale.Table.Management.Ban}
            onClick={() => triggerParticipantAction(p, "ban")}
            className="border-orange-600/20 bg-orange-600/10 text-orange-500 hover:bg-orange-600 hover:text-white"
          />
        )}

        <IconAction
          icon={<Trash2 size={13} />}
          label={locale.Table.Management.Delete}
          onClick={() => triggerParticipantAction(p, "delete")}
          className="border-red-500/20 bg-red-600/10 text-red-500 hover:bg-red-600 hover:text-white"
        />
      </div>
    ),
  },
];

const bannedColumns = [
  {
    key: "nickname",
    size: 1,
    header: locale.Table.Nickname,
    render: (p) => {
      const nickname = p.gameNickname || p.messengerLogin || "N/D";

      return (
        <span
          title={nickname}
          className={`font-black text-[13px] italic tracking-tight break-all block ${
            p.isBanned === "banned" ? "text-red-500" : ""
          }`}
        >
          {truncateWithEllipsis(nickname)}
        </span>
      );
    },
  },

  {
    key: "gameID",
    size: 1,
    header: locale.Table.GameID,
    render: (p) => {
      const gameId =
        p.gameId === "N/D"
          ? locale.AddButton.AddModalWindow.ListRegions.ND
          : p.gameId;

      return (
        <span title={gameId} className="font-mono text-slate-500 font-bold block">
          {truncateWithEllipsis(gameId)}
        </span>
      );
    },
  },

  {
    key: "typeBan",
    size: 1,
    header: locale.Table.ReasonBan,
    thClassName: "text-red-500",
    tdClassName: "text-red-500 font-bold italic truncate",
    render: (p) => p.typeBan || "Ban",
  },

  {
    key: "descriptionBan",
    size: 2,
    header: locale.Table.DescriptionBan,
    thClassName: "text-amber-500/80",
    render: (p) => (
      <div
        className={`text-[10px] leading-snug opacity-80 whitespace-normal break-words ${
          theme === "dark"
            ? "text-slate-300"
            : "text-slate-600"
        }`}
      >
        {p.reason || locale.Table.EmptyDescription}
      </div>
    ),
  },

  {
    key: "bannedAt",
    size: 1,
    header: locale.Table.DateBan,
    thClassName: "text-slate-400",
    tdClassName:
      "opacity-70 italic whitespace-nowrap",
    render: (p) => getRelativeTime(p.bannedAt),
  },

  {
    key: "expiredAt",
    size: 1,
    header: locale.Table.IsExpiring,
    thClassName: "text-slate-400",
    tdClassName: "font-bold whitespace-nowrap",
    render: (p) =>
      p.expiresAt &&
      !p.expiresAt.startsWith("0001") ? (
        <span className="text-amber-500 opacity-80 text-[11px] font-mono">
          {new Date(p.expiresAt).toLocaleString("ru-RU", {
            day: "2-digit",
            month: "2-digit",
            year: "numeric",
            hour: "2-digit",
            minute: "2-digit",
          })}
        </span>
      ) : (
        <span className="text-red-600 uppercase font-black tracking-wider text-[9px] bg-red-600/10 px-1.5 py-0.5 rounded border border-red-600/20">
          {locale.AddButton.AddBanFields.PermanentBanLabel}
        </span>
      ),
  },

  {
    key: "control",
    size: 1.2,
    header: locale.Table.Management.Label,
    render: (p) => (
      <div className="flex items-center justify-start gap-1">
        <IconAction
          icon={<Edit2 size={13} />}
          label={locale.Table.Management.Edit}
          onClick={() => handleOpenEditModal(p)}
          className="border-blue-500/20 bg-blue-600/10 text-blue-500 hover:bg-blue-600 hover:text-white"
        />

        <IconAction
          icon={<ShieldOff size={13} />}
          label={locale.Table.Management.Unban}
          onClick={() => triggerParticipantAction(p, "unban")}
          className="border-green-600/20 bg-green-600/10 text-green-500 hover:bg-green-600 hover:text-white"
        />

        <IconAction
          icon={<Trash2 size={13} />}
          label={locale.Table.Management.Delete}
          onClick={() => triggerParticipantAction(p, "delete")}
          className="border-red-500/20 bg-red-600/10 text-red-500 hover:bg-red-600 hover:text-white"
        />
      </div>
    ),
  },
];

const teamColumns = [
  {
    key: "tempState",
    size: 0.4,
    header: "",
    render: (team) => (
      <div
        className={`flex h-9 w-9 items-center justify-center rounded-lg border ${
          Number(team.temp) === 1
            ? "border-amber-500/40 bg-amber-500/10 text-amber-500"
            : Number(team.temp) === 2
              ? "border-teal-400/40 bg-teal-400/10 text-teal-400"
              : "border-blue-500/40 bg-blue-500/10 text-blue-500"
        }`}
      >
        {Number(team.temp) === 1 ? (
          <TemporaryTeamIcon size={18} />
        ) : Number(team.temp) === 2 ? (
          <Handshake size={17} />
        ) : (
          <Users size={16} />
        )}
      </div>
    ),
  },
  {
    key: "logo",
    size: 0.5,
    header: locale.TableTeamLogo,
    render: (team) => {
      const logo = logoOptions.find((item) => item.value === team.path_logo);
      const preview =
        logo?.dataUrl ||
        (/^(https?:|data:|blob:)/i.test(team.path_logo) ? team.path_logo : "");

      return (
        <div className="flex h-9 w-9 items-center justify-center overflow-hidden rounded-lg border border-white/10 bg-black/10">
          {preview ? (
            <img
              src={preview}
              alt={team.path_logo}
              className="h-full w-full object-contain"
            />
          ) : (
            <ImageIcon size={16} className="text-slate-500 opacity-40" />
          )}
        </div>
      );
    },
  },
  {
    key: "tag",
    size: 0.6,
    header: locale.TableTeamTag,
    render: (team) => (
      <button
        type="button"
        onClick={(event) => {
          event.stopPropagation();
          handleToggleTeamMembers(team);
        }}
        title={team.tag || "—"}
        className={`block max-w-full truncate text-left font-mono font-bold transition-colors hover:text-blue-500 ${
          expandedTeamId === team.id ? "text-blue-500" : "text-slate-500"
        }`}
      >
        {team.tag || "—"}
      </button>
    ),
  },
  {
    key: "name",
    size: 1.2,
    header: locale.TableTeamName,
    render: (team) => (
      <button
        type="button"
        onClick={(event) => {
          event.stopPropagation();
          handleToggleTeamMembers(team);
        }}
        title={team.name || "N/D"}
        className={`block max-w-full break-all text-left font-black text-[13px] italic tracking-tight transition-colors hover:text-blue-500 ${
          expandedTeamId === team.id ? "text-blue-500" : ""
        }`}
      >
        {team.name || "N/D"}
      </button>
    ),
  },
  {
    key: "rating",
    size: 0.8,
    header: locale.Table.Rating,
    thClassName: "text-blue-500",
    render: (team) => (
      <div className="flex items-center gap-1 whitespace-nowrap">
        <button
          type="button"
          onClick={() => handleUpdateTeamRating(team, -10)}
          aria-label="-"
          title="-"
          className="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg border border-red-500/20 bg-red-600/10 text-red-500 transition-colors hover:bg-red-500/20"
        >
          <Minus size={11} />
        </button>
        <span className="w-8 text-center font-black italic text-blue-500 tabular-nums">
          {team.rating || 0}
        </span>
        <button
          type="button"
          onClick={() => handleUpdateTeamRating(team, 10)}
          aria-label="+"
          title="+"
          className="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg border border-green-600/20 bg-green-600/10 text-green-500 transition-colors hover:bg-green-600/20"
        >
          <Plus size={11} />
        </button>
      </div>
    ),
  },
  {
    key: "updated",
    size: 0.6,
    header: locale.Table.UpdatedAt,
    tdClassName: "opacity-60 italic text-[10px] whitespace-nowrap",
    render: (team) => getRelativeTime(team.updated_at),
  },
  {
    key: "control",
    size: 0.55,
    header: locale.Table.Management.Label,
    render: (team) => (
      <div className="flex items-center justify-start gap-1">
        <IconAction
          icon={<ClockFading size={13} />}
          label={Number(team.temp) === 1 ? locale.TeamTempOn : locale.TeamTempOff}
          onClick={() => handleToggleTeamTemp(team)}
          className={
            Number(team.temp) === 1
              ? "border-amber-500/40 bg-amber-500/10 text-amber-500 hover:bg-amber-500/20"
              : "border-slate-500/20 bg-slate-500/5 text-slate-500 opacity-40"
          }
        />
        <IconAction
          icon={<Handshake size={13} />}
          label={Number(team.temp) === 2 ? locale.TeamSponsorOn : locale.TeamSponsorOff}
          onClick={() => handleToggleTeamSponsor(team)}
          className={
            Number(team.temp) === 2
              ? "border-teal-400/40 bg-teal-400/10 text-teal-400 hover:bg-teal-400/20"
              : "border-slate-500/20 bg-slate-500/5 text-slate-500 opacity-40"
          }
        />
        <IconAction
          icon={<Edit2 size={13} />}
          label={locale.Table.Management.Edit}
          onClick={() => handleOpenEditTeamModal(team)}
          className="border-blue-500/20 bg-blue-600/10 text-blue-500 hover:bg-blue-600 hover:text-white"
        />
        <IconAction
          icon={<Trash2 size={13} />}
          label={locale.Table.Management.Delete}
          onClick={() => setTeamDeleteTarget(team)}
          className="border-red-500/20 bg-red-600/10 text-red-500 hover:bg-red-600 hover:text-white"
        />
      </div>
    ),
  },
];

const teamPreparedColumns = prepareColumns(teamColumns);

const sentSetColumns = [
  {
    key: "setId",
    size: 0.4,
    header: twoLineHeader(locale.TableSetID),
    tdClassName: "font-mono font-black tabular-nums",
    render: (item) => {
      const setId = String(item.setId ?? "");
      return (
        <span title={setId} className="block truncate">
          {truncateWithEllipsis(setId, 10)}
        </span>
      );
    },
  },
  {
    key: "tournamentPlatform",
    size: 0.5,
    header: locale.TableTournamentPlatform,
    render: (item) => (
      <PlatformChip platform={item.tournamentPlatform} kind="tournament" />
    ),
  },
  {
    key: "deliveryRef",
    size: 0.5,
    header: twoLineHeader(locale.TableDeliveryMethod),
    render: (item) => {
      const ref = item.deliveryRef || "";
      const slotPart = ref.includes(":") ? Number(ref.split(":")[1]) : NaN;
      return (
        <div className="flex items-center gap-1">
          <PlatformChip platform={item.deliveryMethod} kind="delivery" />
          {Number.isFinite(slotPart) && (
            <span className="text-[10px] opacity-60 font-bold">
              #{slotPart + 1}
            </span>
          )}
        </div>
      );
    },
  },
  {
    key: "state",
    size: 0.5,
    header: twoLineHeader(locale.TableSentSetState),
    render: (item) => (
      <SentSetStateChip
        value={item.state}
        locale={locale}
        colorful={false}
      />
    ),
  },
  {
    key: "sentAtP1",
    size: 1,
    header: twoLineHeader(locale.TableSentAtP1),
    render: (item) =>
      item.declinedAtP1 ? (
        <SentSetDeclineChip
          value={item.declinedAtP1}
          label={locale.DeclineShortLabel}
          lang={lang}
          actor={item.declineActorP1}
          locale={locale}
          themeClasses={themeClasses}
        />
      ) : (
        <SentSetTimeChip value={item.sentAtP1} lang={lang} />
      ),
  },
  {
    key: "sentAtP2",
    size: 1,
    header: twoLineHeader(locale.TableSentAtP2),
    render: (item) =>
      item.declinedAtP2 ? (
        <SentSetDeclineChip
          value={item.declinedAtP2}
          label={locale.DeclineShortLabel}
          lang={lang}
          actor={item.declineActorP2}
          locale={locale}
          themeClasses={themeClasses}
        />
      ) : (
        <SentSetTimeChip value={item.sentAtP2} lang={lang} />
      ),
  },
  {
    key: "control",
    size: 0.15,
    header: "",
    render: (item) => (
      <div className="flex items-center justify-start">
        <IconAction
          icon={<Trash2 size={13} />}
          label={locale.Table.Management.Delete}
          onClick={() => setSentSetDeleteTarget(item)}
          className="border-red-500/20 bg-red-600/10 text-red-500 hover:bg-red-600 hover:text-white"
        />
      </div>
    ),
  },
];

const sentSetPreparedColumns = prepareColumns(sentSetColumns);

const monitoringColumns = [
  {
    key: "correctness",
    size: 0.4,
    header: "",
    render: (item) => {
      const hasError = item.status === "error" || Boolean(item.lastError);

      if (hasError) {
        return (
          <HelpHint
            hint={{
              Title: locale.MonitoringErrorDetails,
              Text: item.lastError || locale.MonitoringStatusError,
            }}
            themeClasses={themeClasses}
            className="!bg-red-500/15 !text-red-500 hover:!bg-red-500/25"
            icon={AlertTriangle}
            iconSize={14}
          />
        );
      }

      return (
        <span
          title={locale.MonitoringStatusRunning}
          className="inline-flex h-5 w-5 items-center justify-center rounded-md bg-green-500/20 text-green-500"
        >
          <CheckCircle2 size={14} />
        </span>
      );
    },
  },
  {
    key: "channelLabel",
    size: 1.2,
    header: locale.MonitoringTableChannel,
    render: (item) => (
      <span className="block truncate font-bold" title={item.channelLabel}>
        {item.channelLabel || `${item.platform} #${Number(item.slot) + 1}`}
      </span>
    ),
  },
  {
    key: "deliveryMethod",
    size: 0.9,
    header: locale.TableDeliveryMethod,
    render: (item) => (
      <PlatformChip platform={item.platform} kind="delivery" />
    ),
  },
  {
    key: "sent",
    size: 0.7,
    header: locale.MonitoringTableSent,
    render: (item) => `${item.sent ?? 0}/${item.total ?? 0}`,
  },
  {
    key: "successRate",
    size: 0.8,
    header: twoLineHeader(locale.MonitoringTableSuccess),
    render: (item) => {
      const rate = Number(item.successRate) || 0;
      return `${rate.toFixed(1)}%`;
    },
  },
  {
    key: "sessionStartedAt",
    size: 1,
    header: locale.MonitoringTableStartedAt,
    thClassName: "whitespace-nowrap",
    render: (item) => <SentSetTimeChip value={item.sessionStartedAt} lang={lang} />,
  },
  {
    key: "sessionStoppedAt",
    size: 1,
    header: locale.MonitoringTableStoppedAt,
    thClassName: "whitespace-nowrap",
    render: (item) => <SentSetTimeChip value={item.sessionStoppedAt} lang={lang} />,
  },
];

const monitoringPreparedColumns = prepareColumns(monitoringColumns);

const columns = prepareColumns(
  activeFilter === "banned"
    ? bannedColumns
    : normalColumns
);

  // Statements for UI
  const [players, setPlayers] = useState([]);
  const [totalCount, setTotalCount] = useState(0);

  useEffect(() => {
    if (databaseMode !== "players" || players.length === 0) return;

    const missing = players
      .map((player) => player.id)
      .filter(
        (id, index, ids) =>
          Boolean(id) &&
          ids.indexOf(id) === index &&
          !Array.isArray(participantContacts[id]),
      );

    if (missing.length === 0) return;

    let cancelled = false;

    Promise.all(
      missing.map(async (id) => {
        try {
          const accounts = await GetParticipantAccounts(id);
          return { id, accounts: Array.isArray(accounts) ? accounts : null };
        } catch (err) {
          console.error(
            "[DatabasePanel] failed to preload participant contacts:",
            err,
          );
          return { id, accounts: null };
        }
      }),
    ).then((results) => {
      if (cancelled) return;

      const loaded = results.filter((result) => Array.isArray(result.accounts));
      if (loaded.length === 0) return;

      setParticipantContacts((prev) => {
        const next = { ...prev };
        loaded.forEach((result) => {
          next[result.id] = result.accounts;
        });
        return next;
      });
    });

    return () => {
      cancelled = true;
    };
  }, [databaseMode, players, participantContacts]);

  const [totalCountAll, setTotalCountAll] = useState(0);
  const [totalCountRating, setTotalCountRating] = useState(0);
  const [totalCountBanned, setTotalCountBanned] = useState(0);

  const [loading, setLoading] = useState(false);
  const [importFilePath, setImportedFilePath] = useState(null);
  const [isImportModalOpen, setIsImportModalOpen] = useState(false);
  const [importFileType, setImportFileType] = useState(null); // 'json' или 'csv'
  const [importGameName, setImportGameName] = useState("-");
  const [isAddChoiceOpen, setIsAddChoiceOpen] = useState(false);
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [editingParticipant, setEditingParticipant] = useState(null);
  const [modalLoading, setModalLoading] = useState(false);
  const [isActionModalOpen, setIsActionModalOpen] = useState(false);
  const [actionModalType, setActionModalType] = useState("ban"); // 'ban' | 'unban' | 'delete'
  const [selectedParticipantForAction, setSelectedParticipantForAction] =
    useState(null);
  const [actionLoading, setActionLoading] = useState(false);
  const [isProgressModalOpen, setIsProgressModalOpen] = useState(false);
  const [teams, setTeams] = useState([]);
  const [teamsLoading, setTeamsLoading] = useState(false);
  const [teamModal, setTeamModal] = useState({ open: false, team: null });
  const [teamSaving, setTeamSaving] = useState(false);
  const [teamDeleteTarget, setTeamDeleteTarget] = useState(null);
  const [teamDeleteLoading, setTeamDeleteLoading] = useState(false);
  const [teamResetOpen, setTeamResetOpen] = useState(false);
  const [teamResetLoading, setTeamResetLoading] = useState(false);
  const [sentSets, setSentSets] = useState([]);
  const [sentSetsLoading, setSentSetsLoading] = useState(false);
  const [monitoring, setMonitoring] = useState([]);
  const [monitoringLoading, setMonitoringLoading] = useState(false);
  const [sentSetDeleteTarget, setSentSetDeleteTarget] = useState(null);
  const [sentSetDeleteLoading, setSentSetDeleteLoading] = useState(false);
  const [importStatus, setImportStatus] = useState(null); // "idle" | "loading" | "success"
  const [importError, setImportError] = useState(null);
  const [importResult, setImportResult] = useState(null);

  const TEAM_FILTER_PAGE_SIZE = 3;
  const filteredTeamFilterOptions = useMemo(() => {
    const query = teamFilterSearch.trim().toLowerCase();
    if (!query) return teams;
    return teams.filter((team) =>
      `${team.name ?? ""} ${team.tag ?? ""}`
        .toLowerCase()
        .includes(query),
    );
  }, [teams, teamFilterSearch]);
  const teamFilterTotalPages = Math.max(
    1,
    Math.ceil(filteredTeamFilterOptions.length / TEAM_FILTER_PAGE_SIZE),
  );
  const safeTeamFilterPage = Math.min(
    teamFilterPage,
    teamFilterTotalPages - 1,
  );
  const pagedTeamFilterOptions = filteredTeamFilterOptions.slice(
    safeTeamFilterPage * TEAM_FILTER_PAGE_SIZE,
    safeTeamFilterPage * TEAM_FILTER_PAGE_SIZE + TEAM_FILTER_PAGE_SIZE,
  );
  const selectedFilterTeam = teams.find(
    (team) => String(team.id) === teamFilter,
  );

  const listRegions = [
    {
      label: locale.AddButton.AddModalWindow.ListRegions.Europe,
      value: "Europe",
    },
    {
      label: locale.AddButton.AddModalWindow.ListRegions.Asia,
      value: "Asia",
    },
    {
      label: locale.AddButton.AddModalWindow.ListRegions.Africa,
      value: "Africa",
    },
    {
      label: locale.AddButton.AddModalWindow.ListRegions.NorthAmerica,
      value: "NorthAmerica",
    },
    {
      label: locale.AddButton.AddModalWindow.ListRegions.SouthAmerica,
      value: "SouthAmerica",
    },
    {
      label: locale.AddButton.AddModalWindow.ListRegions.Other,
      value: "Other",
    },
    {
      label: locale.AddButton.AddModalWindow.ListRegions.ND,
      value: "N/D",
    },
  ];
  const regionsMap = Object.fromEntries(
    listRegions.map((region) => [region.value, region.label]),
  );

  const handleImportFile = async () => {
    const systemFilePath = await OpenImportFile();

    if (!systemFilePath) return;

    const fileName = systemFilePath.split(/[\\/]/).pop();

    const isJson = fileName.toLowerCase().endsWith(".json");
    const isCsv = fileName.toLowerCase().endsWith(".csv");

    if (!isJson && !isCsv) return;

    setImportedFilePath(systemFilePath);
    setImportFileType(isJson ? "json" : "csv");
    setImportGameName("-");
    setIsImportModalOpen(true);
  };

  // Handler for confirm file import of participants
  const handleConfirmFileImport = async (filePath, selectedGameName = "-") => {
    setIsImportModalOpen(false);
    setImportError(null);
    setImportResult(null);
    setImportStatus("loading");
    setIsProgressModalOpen(true);

    try {
      const isBanChecked = activeFilter === "banned";

      const result = await LoadListPlayers(
        filePath,
        nameTournamentPlatform,
        selectedGameName || "-",
        isBanChecked,
      );

      if (!result) {
        throw new Error("null answer from backend");
      }

      const successCount = result.success ?? 0;
      const totalCount = result.total ?? 0;

      setImportResult({ r1: successCount, r2: totalCount });
      if (successCount === 0) {
        setImportStatus("error");
      } else if (successCount !== totalCount) {
        setImportStatus("warning");
      } else {
        setImportStatus("success");
      }

      setImportedFilePath(null);
      setImportFileType(null);

      setTimeout(() => {
        fetchData(false);
      }, 300);
    } catch (err) {
      const errorText = err?.message || err?.toString() || "Unknown error";
      setImportError(errorText);
      setImportStatus("error");
    }
  };

  // Trigger for confirm action with participants
  const triggerParticipantAction = (participant, action) => {
    if (participant) {
      const realId = participant.id ?? participant.Id ?? 0;
      setSelectedParticipantForAction({
        id: realId,
        nickname: participant.gameNickname || participant.nickname || "Unknown",
      });
    } else {
      setSelectedParticipantForAction(null);
    }
    setActionModalType(action);
    setIsActionModalOpen(true);
  };

  // Handler for confirm action with participants
  const handleConfirmAction = async (data) => {
    setActionLoading(true);
    const logActionBanParts = locale.Table.LogsActions.Ban.split("%v");
    const logActionUnbanParts = locale.Table.LogsActions.Unban.split("%v");
    const logActionDeleteParts = locale.Table.LogsActions.Delete.split("%v");
    const logActionRatingParts = locale.Table.LogsActions.Rating.split("%v");
    const logActionErrParts = locale.Table.LogsActions.Err.split("%v");
    try {
      if (data.action === "ban") {
        const banRequest = {
          id: selectedParticipantForAction.id,
          typeBan: data.typeBan,
          reason: data.reason.trim(),
          duration: data.duration,
          unit: data.unit,
          isPermanent: data.isPermanent,
        };
        await AddBanToParticipant(banRequest);
      } else if (data.action === "unban") {
        const unbanRequest = { participantId: selectedParticipantForAction.id };
        await DelBanFromParticipant(unbanRequest);
      } else if (data.action === "delete") {
        const deleteRequest = { id: selectedParticipantForAction.id };
        await DelParticipant(deleteRequest);
      } else if (data.action === "reset_rating_all") {
        const resetRatingRequest = { gameName: activeGameName };
        await ResetRating(resetRatingRequest);
      }

      setIsActionModalOpen(false);
      fetchData(false);
    } catch (err) {
      console.error("Failed do thing under participant: ", err);
    } finally {
      setActionLoading(false);
    }
  };

  // Handler for open modal window for edit data of participant
  const handleOpenEditModal = (participant) => {
    setEditingParticipant(participant);
    setIsModalOpen(true);
  };

  // Handler for actions with participants
  const handleToggleTeamMembers = async (team) => {
    if (expandedTeamId === team.id) {
      setExpandedTeamId(null);
      return;
    }

    setExpandedTeamId(team.id);
    if (teamMembers[team.id]) return;

    setTeamMembersLoading((prev) => ({ ...prev, [team.id]: true }));
    try {
      const list = await GetParticipantsByTeam(team.id);
      setTeamMembers((prev) => ({
        ...prev,
        [team.id]: Array.isArray(list) ? list : [],
      }));
    } catch (err) {
      console.error("[DatabasePanel] failed to load team participants:", err);
      setTeamMembers((prev) => ({ ...prev, [team.id]: [] }));
    } finally {
      setTeamMembersLoading((prev) => ({ ...prev, [team.id]: false }));
    }
  };

  const handleOpenParticipantContacts = async (event, participant, group) => {
    event.stopPropagation();
    const anchorRect = event.currentTarget.getBoundingClientRect();
    const isSamePopover =
      contactsPopover?.participantId === participant.id &&
      contactsPopover?.group === group;

    if (isSamePopover) {
      setContactsPopover(null);
      return;
    }

    setContactsPopover({
      participantId: participant.id,
      group,
      anchorRect,
    });

    if (participantContacts[participant.id]) return;

    try {
      const accounts = await GetParticipantAccounts(participant.id);
      setParticipantContacts((prev) => ({
        ...prev,
        [participant.id]: Array.isArray(accounts) ? accounts : [],
      }));
    } catch (err) {
      console.error("[DatabasePanel] failed to load participant contacts:", err);
    }
  };

  const handleSaveParticipant = async (data) => {
    setModalLoading(true);
    const logActionAddParts = locale.Table.LogsActions.Add.split("%v");
    const logActionAddBanParts = locale.Table.LogsActions.AddBan.split("%v");
    const logActionEditParts = locale.Table.LogsActions.Edit.split("%v");
    const logActionErrParts = locale.Table.LogsActions.Err.split("%v");
    try {
      if (editingParticipant) {
        const updateRequest = {
          id: editingParticipant.id,
          nickname: data.nickname,
          gameId: data.gameId,
          gameName: data.gameName || "-",
          previousGameName: editingParticipant.gameName || activeGameName,
          region: data.region,
          locale: data.locale,
          rating: Number(data.rating),
          teamId: data.teamId ? Number(data.teamId) : null,
          email: data.email || "",
          phone: data.phone || "",
          contacts: data.contacts || [],
          banInfo: data.banInfo
            ? {
                id: editingParticipant.id,
                typeBan: data.banInfo.typeBan,
                reason: data.banInfo.reason,
                duration: Number(data.banInfo.duration),
                unit: data.banInfo.unit,
                isPermanent: data.banInfo.isPermanent,
              }
            : null,
        };
        await EditParticipant(updateRequest);
        setParticipantContacts((prev) => {
          const next = { ...prev };
          delete next[editingParticipant.id];
          return next;
        });
        setTeamMembers({});
        setIsModalOpen(false);
        await fetchData(false, searchQuery);
      } else {
        const response = await AddParticipantWithContacts({
          nickname: data.nickname,
          gameId: data.gameId,
          gameName: data.gameName || "-",
          region: data.region,
          locale: data.locale,
          rating: Number(data.rating),
          teamId: data.teamId ? Number(data.teamId) : null,
          email: data.email || "",
          phone: data.phone || "",
          contacts: data.contacts || [],
        });

        // Open modal window with ban?
        if (data.isDirectBan && data.banInfo) {
          const playerDbId =
            response && typeof response === "object" && "id" in response
              ? response.id
              : Number(response) || Number(data.gameId);

          const banRequest = {
            id: Number(playerDbId),
            typeBan: data.banInfo.typeBan,
            reason: data.banInfo.reason,
            duration: Number(data.banInfo.duration),
            unit: data.banInfo.unit,
            isPermanent: data.banInfo.isPermanent,
            gameName: activeGameName,
          };

          await AddBanToParticipant(banRequest);
          setParticipantContacts({});
          setTeamMembers({});
          setIsModalOpen(false);
          setTimeout(async () => {
            await fetchData(false);
          }, 300);
        } else {
          setParticipantContacts({});
          setTeamMembers({});
          setIsModalOpen(false);
          await fetchData(false);
        }
      }
    } catch (err) {
      console.error(
        `${logActionErrParts[0]} ${data.nickname} ${logActionErrParts[1]} ${err}`,
        err,
      );
    } finally {
      setModalLoading(false);
    }
  };

  // Handler for open modal window for add participant
  const handleOpenAddModal = () => {
    setEditingParticipant(null);
    setIsModalOpen(true);
  };

  const handleManualAddFromChoice = () => {
    setIsAddChoiceOpen(false);
    handleOpenAddModal();
  };

  const handleImportFromChoice = () => {
    setIsAddChoiceOpen(false);
    handleImportFile();
  };

  // Handler for change of rating value
  const handleLocalRatingChange = (participantId, val, nickname, gameName) => {
    setPlayers((prev) =>
      prev.map((p) => (p.id === participantId ? { ...p, rating: val } : p)),
    );
    debouncedRatingUpdate(participantId, gameName || activeGameName, val, nickname);
  };

  // Handler for update rating
  const handleUpdateRating = async (
    participantId,
    gameName,
    newRating,
    nickname,
  ) => {
    const logActionUpdateRating = locale.Table.LogsActions.UpdateRating;
    const logActionErrParts = locale.Table.LogsActions.Err.split("%v");

    console.log("[Rating] handleUpdateRating called:", {
      participantId,
      participantIdType: typeof participantId,
      gameName,
      gameNameType: typeof gameName,
      newRating,
      newRatingType: typeof newRating,
      nickname,
      nicknameType: typeof nickname,
    });

    try {
      console.log("[Rating] Calling EditParticipantStatsRating:", {
        participantId,
        gameName,
        newRating,
      });

      const result = await EditParticipantStatsRating(
        participantId,
        gameName,
        newRating,
      );

      console.log("[Rating] EditParticipantStatsRating success:", result);

      setPlayers((prev) =>
        prev.map((p) =>
          p.id === participantId
            ? { ...p, rating: newRating }
            : p,
        ),
      );

      console.log("[Rating] Player state updated:", {
        participantId,
        newRating,
      });
    } catch (err) {
      console.error("[Rating] EditParticipantStatsRating ERROR:", err);

      console.error("[Rating] Arguments at error:", {
        participantId,
        participantIdType: typeof participantId,
        gameName,
        gameNameType: typeof gameName,
        newRating,
        newRatingType: typeof newRating,
        nickname,
        nicknameType: typeof nickname,
      });

      console.error(
        `${logActionErrParts[0]} ${nickname || "User"}`,
      );
    }
  };

  // Handler for rating values
  const handleUpdateRatingRef = useRef(handleUpdateRating);
  handleUpdateRatingRef.current = handleUpdateRating;

  // Debounce for rating values
  const debouncedRatingUpdate = useMemo(
    () =>
      debounce((participantId, gameName, newValue, nickname) => {
        handleUpdateRatingRef.current(participantId, gameName, newValue, nickname);
      }, 600),
    [],
  );

  const fetchTotalCounts = async () => {
    try {
      const [
        allResponse,
        ratingResponse,
        bannedResponse,
      ] = await Promise.all([
        GetParticipants(
          nameMessengerPlatform,
          nameTournamentPlatform,
          gameFilter,
          1,
          0,
          "",
        ),

        GetParticipantsSortedByRatingList(
          nameMessengerPlatform,
          nameTournamentPlatform,
          gameFilter,
          1,
          0,
          "",
        ),

        GetBanned(
          nameMessengerPlatform,
          nameTournamentPlatform,
          gameFilter,
          1,
          0,
          "",
        ),
      ]);

      const counts = {
        all: allResponse?.totalCount ?? 0,
        rating: ratingResponse?.totalCount ?? 0,
        banned: bannedResponse?.totalCount ?? 0,
      };

      setTotalCountAll(counts.all);
      setTotalCountRating(counts.rating);
      setTotalCountBanned(counts.banned);
      return counts;
    } catch (err) {
      console.error(
        `Failed to get total counts: ${err.message || err}`,
      );
      return null;
    }
  };

  const fetchTeams = async () => {
    setTeamsLoading(true);
    try {
      const response = await GetTeams();
      setTeams(Array.isArray(response?.list) ? response.list : []);
    } catch (err) {
      console.error(`Failed to get teams: ${err?.message || err}`);
    } finally {
      setTeamsLoading(false);
    }
  };

  const handleOpenAddTeamModal = () => {
    setTeamModal({ open: true, team: null });
  };

  const handleOpenEditTeamModal = (team) => {
    setTeamModal({ open: true, team });
  };

  const handleSaveTeam = async (form) => {
    setTeamSaving(true);
    try {
      const request = {
        name: String(form.name ?? "").trim(),
        tag: String(form.tag ?? "").trim(),
        path_logo: form.path_logo ?? "",
        rating: Math.max(0, Number(form.rating) || 0),
        temp: Number(form.temp) || 0,
      };

      if (teamModal.team?.id) {
        await EditTeam({ id: teamModal.team.id, ...request });
      } else {
        await AddTeam(request);
      }

      setTeamModal({ open: false, team: null });
      await fetchTeams();
    } catch (err) {
      console.error(`Failed to save team: ${err?.message || err}`);
    } finally {
      setTeamSaving(false);
    }
  };

  const handleDeleteTeam = async () => {
    if (!teamDeleteTarget?.id) return;

    setTeamDeleteLoading(true);
    try {
      await DeleteTeam({ id: teamDeleteTarget.id });
      setTeamDeleteTarget(null);
      await fetchTeams();
    } catch (err) {
      console.error(`Failed to delete team: ${err?.message || err}`);
    } finally {
      setTeamDeleteLoading(false);
    }
  };

  const handleUpdateTeamRating = async (team, delta) => {
    if (!team?.id) return;

    const newRating = Math.max(0, (Number(team.rating) || 0) + delta);
    try {
      await EditTeam({
        id: team.id,
        name: team.name,
        tag: team.tag,
        path_logo: team.path_logo,
        rating: newRating,
        temp: Number(team.temp) || 0,
      });
      setTeams((prev) =>
        prev.map((item) =>
          item.id === team.id ? { ...item, rating: newRating } : item,
        ),
      );
    } catch (err) {
      console.error(`Failed to update team rating: ${err?.message || err}`);
      await fetchTeams();
    }
  };

  const handleSetTeamTemp = async (team, nextTemp) => {
    if (!team?.id) return;

    const next = Number(nextTemp) || 0;
    try {
      await EditTeam({
        id: team.id,
        name: team.name,
        tag: team.tag,
        path_logo: team.path_logo,
        rating: team.rating,
        temp: next,
      });
      setTeams((prev) =>
        prev.map((item) =>
          item.id === team.id ? { ...item, temp: next } : item,
        ),
      );
    } catch (err) {
      console.error(`Failed to update team temp state: ${err?.message || err}`);
    }
  };

  const handleToggleTeamTemp = (team) => {
    handleSetTeamTemp(team, Number(team.temp) === 1 ? 0 : 1);
  };

  const handleToggleTeamSponsor = (team) => {
    handleSetTeamTemp(team, Number(team.temp) === 2 ? 0 : 2);
  };

  const handleResetTeamRating = async () => {
    setTeamResetLoading(true);
    try {
      await ResetTeamRating();
      setTeamResetOpen(false);
      await fetchTeams();
    } catch (err) {
      console.error(`Failed to reset teams rating: ${err?.message || err}`);
    } finally {
      setTeamResetLoading(false);
    }
  };

  const fetchSentSets = async () => {
    setSentSetsLoading(true);
    try {
      const response = await GetSentSets();
      setSentSets(Array.isArray(response?.list) ? response.list : []);
    } catch (err) {
      console.error(`Failed to get sent sets: ${err?.message || err}`);
    } finally {
      setSentSetsLoading(false);
    }
  };

  const fetchMonitoring = async () => {
    setMonitoringLoading(true);
    try {
      const response = await GetMonitoring();
      setMonitoring(Array.isArray(response?.list) ? response.list : []);
    } catch (err) {
      console.error(`Failed to get monitoring: ${err?.message || err}`);
    } finally {
      setMonitoringLoading(false);
    }
  };

  const handleDeleteSentSet = async () => {
    if (!sentSetDeleteTarget) return;

    setSentSetDeleteLoading(true);
    try {
      await DeleteSentSetByKey({
        setId: sentSetDeleteTarget.setId,
        tournamentPlatform: sentSetDeleteTarget.tournamentPlatform,
        deliveryMethod: sentSetDeleteTarget.deliveryMethod,
        deliveryRef: sentSetDeleteTarget.deliveryRef,
      });
      setSentSetDeleteTarget(null);
      await fetchSentSets();
    } catch (err) {
      console.error(`Failed to delete sent set: ${err?.message || err}`);
    } finally {
      setSentSetDeleteLoading(false);
    }
  };

  // Function of pagination
  const fetchData = async (isNextPage = false, search = undefined) => {
    setLoading(true);

    try {
      const currentOffset = isNextPage ? players.length : 0;
      const currentSearch = search !== undefined ? search : searchQuery;
      const trimmedSearch = currentSearch ? currentSearch.trim() : "";

      let items = [];
      let total = 0;
      if (activeFilter === "banned") {
        const response = await GetBanned(
          nameMessengerPlatform,
          nameTournamentPlatform,
          gameFilter,
          limit,
          currentOffset,
          trimmedSearch,
        );

        if (response) {
          const rawList = response.list || [];

          items = rawList.map((b) => ({
            ...b,
            id: b.id !== undefined ? b.id : b.Id,
            nickname: b.gameNickname || b.nickname,
            gameId: b.gameId || b.gameID,
          }));

          total = response.totalCount || items.length;
        }
      } else if (activeFilter === "rating") {
        const response = await GetParticipantsSortedByRatingList(
          nameMessengerPlatform,
          nameTournamentPlatform,
          gameFilter,
          limit,
          currentOffset,
          trimmedSearch,
        );

        if (response) {
          items = response.items || [];
          total = response.totalCount ?? 0;
        }
      } else {
        const response = await GetParticipants(
          nameMessengerPlatform,
          nameTournamentPlatform,
          gameFilter,
          limit,
          currentOffset,
          trimmedSearch,
        );

        if (response) {
          items = response.items || [];
          total = response.totalCount ?? 0;
        }
      }

      if (isNextPage) {
        setPlayers((prev) => [...prev, ...items]);
      } else {
        setPlayers(items);
      }

      if (activeFilter === "banned") {
        setTotalCountBanned(total);
      } else if (activeFilter === "rating") {
        setTotalCountRating(total);
      } else {
        setTotalCountAll(total);
      }

      setTotalCount(total);
    } catch (err) {
      console.error(`Failed to get list: ${err.message || err}`);
    } finally {
      setLoading(false);
    }
  };

  const participantsChangedHandlerRef = useRef(null);
  const participantRefreshTimerRef = useRef(null);

  participantsChangedHandlerRef.current = async () => {
    if (!isPlayersMode) return;

    const wasFullyLoaded = players.length >= totalCount;
    const counts = await fetchTotalCounts();
    if (!counts) return;

    const nextTotal =
      activeFilter === "banned"
        ? counts.banned
        : activeFilter === "rating"
          ? counts.rating
          : counts.all;

    if (wasFullyLoaded && nextTotal > players.length) {
      await fetchData(true, searchQuery);
      return;
    }

    setTotalCount(nextTotal);
  };

  useEffect(() => {
    const cancel = EventsOn("db:participants-changed", () => {
      if (!isPlayersMode) return;

      if (participantRefreshTimerRef.current) {
        clearTimeout(participantRefreshTimerRef.current);
      }

      participantRefreshTimerRef.current = setTimeout(() => {
        participantRefreshTimerRef.current = null;
        void participantsChangedHandlerRef.current?.();
      }, 750);
    });

    return () => {
      if (participantRefreshTimerRef.current) {
        clearTimeout(participantRefreshTimerRef.current);
        participantRefreshTimerRef.current = null;
      }
      if (typeof cancel === "function") {
        cancel();
      }
    };
  }, [isPlayersMode]);

  // Debounce for fetch
  const debouncedFetch = useMemo(
  () =>
    debounce((query) => {
      fetchDataRef.current(false, query);
    }, 500),
  [],
);

  // Handler for search line
  const handleSearchChange = (e) => {
    const value = e.target.value;
    updateSearchQuery(value);
    if (isPlayersMode) {
      debouncedFetch(value);
    }
  };

  useEffect(() => {
    if (
      loading ||
      players.length === 0 ||
      players.length >= totalCount
    ) {
      return;
    }

    const container = bodyScrollRef.current;

    if (!container) {
      return;
    }

    // If table not create a scroll,
    // then text page not enogth for fill case.
    if (container.scrollHeight <= container.clientHeight) {
      fetchDataRef.current(true);
    }
  }, [players.length, totalCount, loading]);

  // Trigger for search line
  useEffect(() => {
    fetchDataRef.current = (isNext, search) => fetchData(isNext, search);
  }, [gameFilter, activeFilter, players.length, searchQuery]);

  // Fetch data for pagination
  const fetchDataRef = useRef(fetchData);
  fetchDataRef.current = fetchData;
  
  // Trigger for pagination
  useEffect(() => {
    const tableContainer = document.getElementById("table-scroll-container");
    if (!tableContainer) return;

    const handleScroll = () => {
      const { scrollTop, scrollHeight, clientHeight } = tableContainer;
      if (
        scrollHeight - scrollTop - clientHeight < 100 &&
        !loading &&
        players.length < totalCount
      ) {
        fetchDataRef.current(true);
      }
    };

    tableContainer.addEventListener("scroll", handleScroll);
    return () => tableContainer.removeEventListener("scroll", handleScroll);
  }, [loading, players.length, totalCount]);

  // Switch to selected game
  useEffect(() => {
    if (isPlayersMode) {
      fetchData(false);
    }
  }, [gameFilter, activeFilter, isPlayersMode]);

  useEffect(() => {
    fetchTeams();
  }, []);

  useEffect(() => {
    if (isTeamsMode) {
      fetchTeams();
    }
    if (databaseMode === "notifications") {
      fetchSentSets();
    }
    if (isMonitoringMode) {
      fetchMonitoring();
    }
  }, [databaseMode]);

  // Update count for every filter
  useEffect(() => {
    fetchTotalCounts();
  }, [
    gameFilter,
    nameMessengerPlatform,
    nameTournamentPlatform,
  ]);

  // Filter list of players for table
  const filteredPlayers = useMemo(() => {
    let list = players ? [...players] : [];
    const query = searchQuery.trim();

    if (query && searchFields.length > 0) {
      list = list.filter((player) => {
        const values = {
          nickname:
            player.gameNickname ||
            player.nickname ||
            player.messengerLogin,
          gameId: player.gameId,
          region: `${player.region ?? ""} ${
            regionsMap[player.region] ?? ""
          }`,
          messenger: player.messengerLogin,
          tournament: player.tournamentPlatformLogin,
        };

        return searchFields.some((field) =>
          matchesSearchField(values[field], query),
        );
      });
    }

    if (activeFilter === "banned") {
      return list;
    }

    if (activeFilter === "rating") {
      return list
        .sort((a, b) => (b.rating || 0) - (a.rating || 0));
    }

    return list;
  }, [players, activeFilter, searchQuery, searchFields, regionsMap]);

  const filteredTeams = useMemo(() => {
    let list = teams;
    if (teamFilter) {
      list = list.filter((team) => String(team.id) === teamFilter);
    }

    const typeValue =
      teamTypeFilter === "standard"
        ? 0
        : teamTypeFilter === "temporary"
          ? 1
          : teamTypeFilter === "sponsor"
            ? 2
            : null;

    if (typeValue !== null) {
      list = list.filter((team) => Number(team.temp) === typeValue);
    }

    const query = searchQuery.trim();
    if (!query || searchFields.length === 0) return list;

    return list.filter((team) => {
      const values = {
        teamName: team.name,
        teamTag: team.tag,
      };

      return searchFields.some((field) =>
        matchesSearchField(values[field], query),
      );
    });
  }, [teams, teamFilter, teamTypeFilter, searchQuery, searchFields]);

  const filteredSentSets = useMemo(() => {
    let list = sentSets;

    if (statusFilter === "declined") {
      list = list.filter(
        (item) =>
          hasDeclineTimestamp(item.declinedAtP1) ||
          hasDeclineTimestamp(item.declinedAtP2),
      );
    } else if (Number(statusFilter) > 0) {
      list = list.filter((item) => Number(item.state) === Number(statusFilter));
    }

    if (
      integrationFilter.length > 0 &&
      integrationFilter.length !== INTEGRATION_OPTIONS.length
    ) {
      const selected = new Set(integrationFilter);
      list = list.filter(
        (item) =>
          selected.has(normalizeIntegrationKey(item.tournamentPlatform)) ||
          selected.has(normalizeIntegrationKey(item.deliveryMethod)),
      );
    }

    const query = searchQuery.trim();
    if (!query || searchFields.length === 0) return list;

    return list.filter((item) => {
      const values = {
        setId: item.setId,
        tournamentPlatform: item.tournamentPlatform,
        deliveryMethod: item.deliveryMethod,
        tournamentSlug: item.tournamentSlug,
        state: item.state,
      };

      return searchFields.some((field) =>
        matchesSearchField(values[field], query),
      );
    });
  }, [
    sentSets,
    statusFilter,
    integrationFilter,
    searchQuery,
    searchFields,
  ]);

  const filteredMonitoring = useMemo(() => {
    const query = searchQuery.trim();
    if (!query || searchFields.length === 0) return monitoring;

    return monitoring.filter((item) => {
      const values = {
        channelLabel: item.channelLabel,
        platform: item.platform,
        sent: `${item.sent ?? 0}/${item.total ?? 0}`,
        successRate: item.successRate,
        sessionStartedAt: item.sessionStartedAt,
        sessionStoppedAt: item.sessionStoppedAt,
      };

      return searchFields.some((field) =>
        matchesSearchField(values[field], query),
      );
    });
  }, [monitoring, searchQuery, searchFields]);

  // Function for prepare text of contact participant
  const getParticipantCopyText = async (participant) => {
    const nd = locale.AddButton.AddModalWindow.ListRegions.ND;
    let accounts = participantContacts[participant.id];

    if (!Array.isArray(accounts) && participant.id) {
      try {
        const loaded = await GetParticipantAccounts(participant.id);
        accounts = Array.isArray(loaded) ? loaded : [];
        setParticipantContacts((prev) => ({
          ...prev,
          [participant.id]: accounts,
        }));
      } catch (err) {
        console.error(
          "[DatabasePanel] failed to load contacts for copy:",
          err,
        );
      }
    }

    const platformLabel = {
      startgg: "Start.gg",
      challonge: "Challonge",
      discord: "Discord",
      telegram: "Telegram",
      email: "Email",
      phone: "Phone",
    };

    const formatValue = (value) => {
      const text = String(value ?? "").trim();
      return text && text !== "N/D" ? text : nd;
    };

    if (Array.isArray(accounts)) {
      const groups = {
        tournament: [],
        messenger: [],
        connection: [],
      };

      accounts.forEach((account) => {
        const platform = normalizeContactPlatform(account.platform_name);
        if (TOURNAMENT_CONTACT_PLATFORMS.has(platform)) {
          groups.tournament.push(account);
        } else if (MESSENGER_CONTACT_PLATFORMS.has(platform)) {
          groups.messenger.push(account);
        } else if (CONNECTION_CONTACT_PLATFORMS.has(platform)) {
          groups.connection.push(account);
        }
      });

      const lines = [];
      groups.tournament.forEach((account) => {
        const platform = normalizeContactPlatform(account.platform_name);
        lines.push(
          `${platformLabel[platform] ?? account.platform_name} | Login: ${formatValue(account.platform_login)}`,
        );
      });
      groups.messenger.forEach((account) => {
        const platform = normalizeContactPlatform(account.platform_name);
        lines.push(
          `${platformLabel[platform] ?? account.platform_name} | Login: ${formatValue(account.platform_login)}`,
        );
      });
      groups.connection.forEach((account) => {
        const platform = normalizeContactPlatform(account.platform_name);
        lines.push(
          `${platformLabel[platform] ?? account.platform_name} | ${formatValue(account.contact_data || account.platform_login)}`,
        );
      });

      if (lines.length > 0) {
        return lines.join(String.fromCharCode(10));
      }
    }

    return [
      `${nameTournamentPlatform} | Login: ${formatValue(participant.tournamentPlatformLogin)}`,
      `${nameMessengerPlatform} | Login: ${formatValue(participant.messengerLogin)}`,
      `Email | ${formatValue(participant.email)}`,
      `Phone | ${formatValue(participant.phone)}`,
    ].join(String.fromCharCode(10));
  };

  // Function for get time
  const getRelativeTime = (dateString) => {
    if (!dateString || dateString.startsWith("0001")) return "—";
    const date = new Date(dateString);
    const now = new Date();
    const diffInSeconds = Math.floor((now - date) / 1000);

    if (diffInSeconds < 60) return `${locale.Table.TimeRemains.JustNow}`;
    if (diffInSeconds < 3600)
      return `${Math.floor(diffInSeconds / 60)} ${locale.Table.TimeRemains.MinAgo}`;
    if (diffInSeconds < 86400)
      return `${Math.floor(diffInSeconds / 3600)} ${locale.Table.TimeRemains.HourAgo}`;
    return date.toLocaleDateString(lang === "EN" ? "en-US" : "ru-RU");
  };

  // One horizontal scroll for 2 tables
  const headerScrollRef = useRef(null);
  const bodyScrollRef = useRef(null);
  const syncScroll = (source) => {
    if (source === "header") {
      if (headerScrollRef.current && bodyScrollRef.current) {
        bodyScrollRef.current.scrollLeft = headerScrollRef.current.scrollLeft;
      }
    } else {
      if (headerScrollRef.current && bodyScrollRef.current) {
        headerScrollRef.current.scrollLeft = bodyScrollRef.current.scrollLeft;
      }
    }
  };

  const formatImportMessage = (template, values) => {
    let result = template;

    for (const value of values) {
      result = result.replace("%v", value);
    }

    return result;
  };

  const getImportMessage = () => {
    const messages = locale.AddButton.ImportFile.LoadingImportFileModalWindows;
    const isLoading = importStatus === "loading";
    const isError = importStatus === "error";
    const isWarning = importStatus === "warning";
    const isSuccess = importStatus === "success";

    if (isLoading) {
      return messages.WriteParticipantsInDBMsg;
    }

    if (isWarning) {
      return messages.WarningStatusText;
    }

    if (isError) {
      return `${messages.ErrorImportFileMsg} ${importError}`;
    }

    if (isSuccess) {
      const successCount = importResult?.r1 ?? importResult?.s ?? 0;
      const totalCount = importResult?.r2 ?? importResult?.t ?? 0;

      const template =
        activeFilter === "banned"
          ? messages.SuccessImportBanListMsg
          : messages.SuccessImportDBMsg;

      return formatImportMessage(template, [
        successCount,
        totalCount,
      ]);
    }

    return messages.InitImportFileMsg;
  };

  const importMessage = getImportMessage();
  
  let importProgress = 0;

  if (importStatus === "loading") {
    importProgress = 50;
  }

  if (
    importStatus === "success" ||
    importStatus === "warning" ||
    importStatus === "error"
  ) {
    importProgress = 100;
  }

  return (
    <PanelTemplate themeClasses={themeClasses}>
      <div className="w-full h-full min-h-0 flex flex-col">
        <div className="flex-1 min-h-0 flex flex-col gap-4">
          {/* Main Action Bar */}
          <div className="flex w-full flex-col items-stretch gap-2 lg:flex-row lg:flex-nowrap">
            {(isPlayersMode || isTeamsMode) && (
              <ToolbarButton
                icon={<Plus size={16} />}
                label={locale.AddField}
                onClick={
                  isTeamsMode
                    ? handleOpenAddTeamModal
                    : () => setIsAddChoiceOpen(true)
                }
                className="bg-blue-700 text-white hover:bg-blue-600"
              />
            )}

            {/* Search panel */}
            <div
              className={`flex min-h-11 w-full min-w-0 items-center rounded-xl border focus-within:ring-2 focus-within:ring-blue-600/20 ${
                theme === "dark"
                  ? "bg-black/40 border-white/10"
                  : "bg-white border-slate-200"
              }`}
            >
              <div className="relative h-full min-h-11 min-w-0 flex-1">
                <Search
                  size={16}
                  className="absolute left-5 top-1/2 -translate-y-1/2 text-slate-500"
                />
                <input
                  value={searchQuery}
                  onChange={handleSearchChange}
                  type="text"
                  placeholder={
                    isPlayersMode
                      ? locale.SearchLineLabel
                      : isTeamsMode
                        ? locale.TeamSearchLabel
                        : isMonitoringMode
                          ? locale.MonitoringSearchLabel
                          : locale.SentSetSearchLabel
                  }
                  className={`h-full min-h-11 w-full min-w-0 bg-transparent pl-12 pr-2 text-[12px] font-bold outline-none ${
                    theme === "dark"
                      ? "text-white placeholder:text-slate-500"
                      : "text-slate-900 placeholder:text-slate-400"
                  }`}
                />
              </div>

              {!isMonitoringMode && (
              <div
                ref={filterAnchorRef}
                className="flex shrink-0 items-center gap-1 pr-2"
              >
                <button
                  type="button"
                  onClick={() => {
                    if (!filterMenuOpen) {
                      setGameSearch("");
                      setGamePage(0);
                      setTeamFilterSearch("");
                      setTeamFilterPage(0);
                    }
                    setFilterMenuOpen((prev) => !prev);
                  }}
                  title={locale.SearchFieldsLabel}
                  aria-label={locale.SearchFieldsLabel}
                  className={`flex h-10 w-10 items-center justify-center rounded-lg border transition-colors ${
                    filterMenuOpen || hasAnyFilter
                      ? "border-blue-500/40 bg-blue-600/15 text-blue-500"
                      : `${themeClasses.field} text-slate-500`
                  }`}
                >
                  {hasAnyFilter ? (
                    <FunnelPlus size={18} />
                  ) : (
                    <Filter size={18} />
                  )}
                </button>
                {selectedFilterGame && (
                  <span
                    title={selectedFilterGame.label}
                    className="flex h-10 max-w-[10rem] items-center gap-1 rounded-lg border border-blue-500/30 bg-blue-600/10 px-2 text-[9px] font-black uppercase italic text-blue-500"
                  >
                    <SearchCheck size={18} className="shrink-0" />
                    <span className="truncate">
                      {gameAbbreviation(selectedFilterGame.label)}
                    </span>
                  </span>
                )}
                {teamFilter && selectedFilterTeam && (
                  <span
                    title={selectedFilterTeam.name}
                    className="flex h-10 max-w-[10rem] items-center gap-1 rounded-lg border border-purple-500/30 bg-purple-600/10 px-2 text-[9px] font-black uppercase italic text-purple-500"
                  >
                    <SearchCheck size={18} className="shrink-0" />
                    <span className="truncate">
                      {truncateWithEllipsis(
                        selectedFilterTeam.tag || selectedFilterTeam.name,
                        16,
                      )}
                    </span>
                  </span>
                )}
                {hasAnyFilter && (
                  <button
                    type="button"
                    onClick={() => {
                      updateCurrentModeFilters({
                        game: "",
                        team: "",
                        teamType: "all",
                        status: 0,
                        searchFields: defaultSearchFields,
                        integrations: INTEGRATION_OPTIONS.map(
                          (option) => option.value,
                        ),
                      });
                      setFilterMenuOpen(false);
                    }}
                    title={locale.ResetSearchFieldsLabel}
                    aria-label={locale.ResetSearchFieldsLabel}
                    className="flex h-10 w-10 items-center justify-center rounded-lg border border-red-500/30 bg-red-600/10 text-red-500 transition-colors hover:bg-red-600 hover:text-white"
                  >
                    <FilterX size={18} />
                  </button>
                )}
              </div>
              )}
            </div>

            <div className="w-full shrink-0 lg:ml-auto lg:w-[30rem]">
              <ToggleSwitch
                compact
                dense
                label={
                  <>
                    {locale.ModeLabel}
                    <HotkeyHint
                      actionIds={["nextMode", "nextPlayerFilter"]}
                      hint={locale.ModeHint}
                      themeClasses={themeClasses}
                    />
                  </>
                }
                value={databaseMode}
                options={databaseModeOptions}
                color="amber"
                themeClasses={themeClasses}
                onChange={setDatabaseMode}
              />
            </div>
          </div>

          {filterMenuOpen &&
            createPortal(
              <div
                ref={filterMenuRef}
                style={filterMenuStyle || HIDDEN_MENU_STYLE}
                className={`rounded-xl border p-2 shadow-2xl ${themeClasses.card}`}
              >
                <div className="px-2 pb-1 text-[9px] font-black uppercase italic opacity-60">
                  {locale.GamesLabel}
                </div>
                <div
                  className={`mx-2 mb-2 flex items-center gap-2 rounded-lg border px-2 py-1 ${themeClasses.field}`}
                >
                  <Search size={12} className="shrink-0 opacity-50" />
                  <input
                    type="text"
                    value={gameSearch}
                    onChange={(event) => {
                      setGameSearch(event.target.value);
                      setGamePage(0);
                    }}
                    placeholder={locale.GameSearchLabel}
                    className="w-full bg-transparent text-[11px] font-bold outline-none"
                  />
                </div>
                <div className="mb-1 max-h-[8.5rem] overflow-y-auto custom-scrollbar">
                  <div className="grid gap-0.5">
                    <label className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-xs font-bold transition-colors hover:bg-blue-600/10">
                      <input
                        type="radio"
                        name="database-game-filter"
                        checked={gameFilter === ""}
                        onChange={() => {
                          updateCurrentModeFilters({ game: "" });
                          setFilterMenuOpen(false);
                        }}
                        className="h-3.5 w-3.5 accent-blue-600"
                      />
                      <span>{locale.Filters.All}</span>
                    </label>
                    {pagedGameOptions.map((game) => (
                      <label
                        key={game.value}
                        className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-xs font-bold transition-colors hover:bg-blue-600/10"
                      >
                        <input
                          type="radio"
                          name="database-game-filter"
                          checked={gameFilter === game.value}
                          onChange={() => {
                            updateCurrentModeFilters({ game: game.value });
                            setSelectedGame(game.value);
                            setFilterMenuOpen(false);
                          }}
                          className="h-3.5 w-3.5 accent-blue-600"
                        />
                        <span>{game.label}</span>
                      </label>
                    ))}
                    {filteredGameOptions.length === 0 && (
                      <div className="px-2 py-2 text-center text-[10px] font-black uppercase italic text-slate-500">
                        —
                      </div>
                    )}
                  </div>
                </div>
                {gameTotalPages > 1 && (
                  <div className="mb-2 flex items-center justify-between gap-2 border-b border-white/10 pb-2">
                    <button
                      type="button"
                      onClick={() => setGamePage(Math.max(0, safeGamePage - 1))}
                      disabled={safeGamePage <= 0}
                      className="flex h-6 w-6 items-center justify-center rounded-md border border-white/10 text-slate-400 transition-colors hover:bg-white/5 disabled:opacity-30"
                    >
                      <ChevronLeft size={13} />
                    </button>
                    <span className="text-[10px] font-black italic tabular-nums text-slate-500">
                      {safeGamePage + 1} / {gameTotalPages}
                    </span>
                    <button
                      type="button"
                      onClick={() =>
                        setGamePage(Math.min(gameTotalPages - 1, safeGamePage + 1))
                      }
                      disabled={safeGamePage >= gameTotalPages - 1}
                      className="flex h-6 w-6 items-center justify-center rounded-md border border-white/10 text-slate-400 transition-colors hover:bg-white/5 disabled:opacity-30"
                    >
                      <ChevronRight size={13} />
                    </button>
                  </div>
                )}

                {!isNotificationsMode && !isMonitoringMode && (
                  <>
                <div className="px-2 pb-1 text-[9px] font-black uppercase italic opacity-60">
                  {locale.ModeTeams}
                </div>
                <div
                  className={`mx-2 mb-2 flex items-center gap-2 rounded-lg border px-2 py-1 ${themeClasses.field}`}
                >
                  <Search size={12} className="shrink-0 opacity-50" />
                  <input
                    type="text"
                    value={teamFilterSearch}
                    onChange={(event) => {
                      setTeamFilterSearch(event.target.value);
                      setTeamFilterPage(0);
                    }}
                    placeholder={locale.TeamSearchLabel}
                    className="w-full bg-transparent text-[11px] font-bold outline-none"
                  />
                </div>
                <div className="mb-1 max-h-[8.5rem] overflow-y-auto custom-scrollbar">
                  <div className="grid gap-0.5">
                    <label className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-xs font-bold transition-colors hover:bg-blue-600/10">
                      <input
                        type="radio"
                        name="database-team-filter"
                        checked={teamFilter === ""}
                        onChange={() => {
                          updateCurrentModeFilters({ team: "" });
                          setFilterMenuOpen(false);
                        }}
                        className="h-3.5 w-3.5 accent-blue-600"
                      />
                      <span>{locale.Filters.All}</span>
                    </label>
                    {pagedTeamFilterOptions.map((team) => (
                      <label
                        key={team.id}
                        className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-xs font-bold transition-colors hover:bg-blue-600/10"
                      >
                        <input
                          type="radio"
                          name="database-team-filter"
                          checked={teamFilter === String(team.id)}
                          onChange={() => {
                            updateCurrentModeFilters({ team: String(team.id) });
                            setFilterMenuOpen(false);
                          }}
                          className="h-3.5 w-3.5 accent-blue-600"
                        />
                        <span className="truncate">
                          {team.tag ? `[${team.tag}] ${team.name}` : team.name}
                        </span>
                      </label>
                    ))}
                    {filteredTeamFilterOptions.length === 0 && (
                      <div className="px-2 py-2 text-center text-[10px] font-black uppercase italic text-slate-500">
                        —
                      </div>
                    )}
                  </div>
                </div>
                {teamFilterTotalPages > 1 && (
                  <div className="mb-2 flex items-center justify-between gap-2 border-b border-white/10 pb-2">
                    <button
                      type="button"
                      onClick={() =>
                        setTeamFilterPage(Math.max(0, safeTeamFilterPage - 1))
                      }
                      disabled={safeTeamFilterPage <= 0}
                      className="flex h-6 w-6 items-center justify-center rounded-md border border-white/10 text-slate-400 transition-colors hover:bg-white/5 disabled:opacity-30"
                    >
                      <ChevronLeft size={13} />
                    </button>
                    <span className="text-[10px] font-black italic tabular-nums text-slate-500">
                      {safeTeamFilterPage + 1} / {teamFilterTotalPages}
                    </span>
                    <button
                      type="button"
                      onClick={() =>
                        setTeamFilterPage(
                          Math.min(
                            teamFilterTotalPages - 1,
                            safeTeamFilterPage + 1,
                          ),
                        )
                      }
                      disabled={safeTeamFilterPage >= teamFilterTotalPages - 1}
                      className="flex h-6 w-6 items-center justify-center rounded-md border border-white/10 text-slate-400 transition-colors hover:bg-white/5 disabled:opacity-30"
                    >
                      <ChevronRight size={13} />
                    </button>
                  </div>
                )}

                {isTeamsMode && (
                  <>
                    <div className="px-2 pb-1 text-[9px] font-black uppercase italic opacity-60">
                      {locale.TeamTypeLabel}
                    </div>
                    <div className="mb-2 grid grid-cols-2 gap-1 border-b border-white/10 pb-2">
                      {[
                        { value: "all", label: locale.Filters.All },
                        { value: "standard", label: locale.TeamTypeStandard },
                        { value: "temporary", label: locale.TeamTypeTemporary },
                        { value: "sponsor", label: locale.TeamTypeSponsor },
                      ].map((option) => (
                        <label
                          key={option.value}
                          className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-xs font-bold transition-colors hover:bg-blue-600/10"
                        >
                          <input
                            type="radio"
                            name="database-team-type-filter"
                            checked={teamTypeFilter === option.value}
                            onChange={() => {
                              updateCurrentModeFilters({
                                teamType: option.value,
                              });
                              setFilterMenuOpen(false);
                            }}
                            className="h-3.5 w-3.5 accent-blue-600"
                          />
                          <span>{option.label}</span>
                        </label>
                      ))}
                    </div>
                  </>
                )}

                <div className="px-2 pb-1 text-[9px] font-black uppercase italic opacity-60">
                  {locale.SearchFieldsLabel}
                </div>
                <div className="grid grid-cols-2 gap-1">
                  {searchFieldOptions.map((option) => (
                    <label
                      key={option.value}
                      className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-xs font-bold transition-colors hover:bg-blue-600/10"
                    >
                      <input
                        type="checkbox"
                        checked={isSearchFieldSelected(option.value)}
                        onChange={() => toggleSearchField(option.value)}
                        className="h-3.5 w-3.5 accent-blue-600"
                      />
                      <span>{option.label}</span>
                    </label>
                  ))}
                </div>
                  </>
                )}

                {isNotificationsMode && (
                  <>
                    <div className="px-2 pb-1 text-[9px] font-black uppercase italic opacity-60">
                      {locale.TableSentSetState}
                    </div>
                    <div className="mb-2 grid gap-0.5 border-b border-white/10 pb-2">
                      {[
                        { value: 0, label: locale.Filters.All },
                        { value: 1, label: locale.SentSetStatePending },
                        { value: 2, label: locale.SentSetStateInProgress },
                        { value: 3, label: locale.SentSetStateCompleted },
                        { value: "declined", label: locale.Filters.Declines },
                      ].map((option) => (
                        <label
                          key={option.value}
                          className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-xs font-bold transition-colors hover:bg-blue-600/10"
                        >
                          <input
                            type="radio"
                            name="database-status-filter"
                            checked={statusFilter === option.value}
                            onChange={() => {
                              updateCurrentModeFilters({ status: option.value });
                              setFilterMenuOpen(false);
                            }}
                            className="h-3.5 w-3.5 accent-blue-600"
                          />
                          <span>{option.label}</span>
                        </label>
                      ))}
                    </div>

                    <div className="px-2 pb-1 text-[9px] font-black uppercase italic opacity-60">
                      {locale.IntegrationsLabel}
                    </div>
                    <div className="grid gap-0.5">
                      {INTEGRATION_OPTIONS.map((option) => (
                        <label
                          key={option.value}
                          className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-xs font-bold transition-colors hover:bg-blue-600/10"
                        >
                          <input
                            type="checkbox"
                            checked={integrationFilter.includes(option.value)}
                            onChange={() => toggleIntegration(option.value)}
                            className="h-3.5 w-3.5 accent-blue-600"
                          />
                          <span>{option.label}</span>
                        </label>
                      ))}
                    </div>
                  </>
                )}
              </div>,
              document.body,
            )}

          {/* Table title and filters */}
          <div className="flex shrink-0 flex-wrap items-center justify-between gap-2 py-1">
            <span className="text-sm font-black uppercase italic tracking-wider">
              {databaseModeTitle}
            </span>
            {isPlayersMode && (
              <div className="ml-auto flex flex-wrap items-center gap-2">
                {activeFilter === "rating" && (
                  <button
                    type="button"
                    onClick={() =>
                      triggerParticipantAction(null, "reset_rating_all")
                    }
                    className="flex min-h-11 items-center gap-2 rounded-xl border border-red-500/20 bg-red-600/10 px-4 text-[10px] font-black uppercase italic tracking-wider text-red-500 transition-colors hover:bg-red-600 hover:text-white"
                  >
                    <RotateCcw size={14} />
                    <span>{locale.ResetRatingButton.Title}</span>
                  </button>
                )}
                <div
                  className={`flex min-h-11 items-stretch gap-1 rounded-xl border p-1 ${
                    theme === "dark"
                      ? "bg-black/20 border-white/5"
                      : "bg-slate-100 border-slate-200"
                  }`}
                >
                {[
                  {
                    id: "all",
                    label: `${locale.Filters.All} (${totalCountAll})`,
                    icon: <LayoutGrid size={14} />,
                  },
                  {
                    id: "rating",
                    label: `${locale.Filters.Rating} (${totalCountRating})`,
                    icon: <Trophy size={14} />,
                  },
                  {
                    id: "banned",
                    label: `${locale.Filters.BanList} (${totalCountBanned})`,
                    icon: <ShieldAlert size={14} />,
                  },
                ].map((tab) => (
                  <button
                    key={tab.id}
                    onClick={() => updateCurrentModeFilters({ active: tab.id })}
                    className={`flex items-center gap-2 rounded-lg px-4 text-[10px] font-black uppercase italic whitespace-nowrap ${
                      activeFilter === tab.id
                        ? "bg-blue-600 text-white shadow-md"
                        : "text-slate-500 hover:text-blue-500"
                    }`}
                  >
                    {tab.icon} {tab.label}
                  </button>
                ))}
                </div>
              </div>
            )}
            {isTeamsMode && (
              <button
                type="button"
                onClick={() => setTeamResetOpen(true)}
                className="ml-auto flex min-h-11 items-center gap-2 rounded-xl border border-red-500/20 bg-red-600/10 px-4 text-[10px] font-black uppercase italic tracking-wider text-red-500 transition-colors hover:bg-red-600 hover:text-white"
              >
                <RotateCcw size={14} />
                <span>{locale.ResetRatingButton.Label}</span>
              </button>
            )}
          </div>

          {isPlayersMode ? (
            <>
              {/* Header table */}
              <div
                ref={headerScrollRef}
                onScroll={() => syncScroll("header")}
                className={`${theme === "dark" ? "bg-[#111]" : "bg-slate-100"} border-b border-white/5 overflow-hidden pr-[10px]`}
              >
                <table className="w-full text-left text-[11px] table-fixed min-w-[800px]">
                  <TableHeader
                    columns={columns}
                    theme={theme}
                  />
                </table>
              </div>

              {/* Body table */}
              <div
                ref={bodyScrollRef}
                onScroll={() => syncScroll("body")}
                id="table-scroll-container"
                className="flex-1 min-h-0 overflow-auto custom-scrollbar"
              >
                <table className="w-full text-left text-[11px] table-fixed min-w-[800px] border-collapse">
                  <TableBody
                    players={filteredPlayers}
                    columns={columns}
                    locale={locale}
                    loading={loading}
                    rowClassName={(player) =>
                      activeFilter === "all" && player.isBanned === "banned"
                        ? theme === "dark"
                          ? "bg-red-500/10"
                          : "bg-red-50"
                        : ""
                    }
                  />
                </table>
              </div>
            </>
          ) : isTeamsMode ? (
            <>
              {/* Teams header */}
              <div
                ref={headerScrollRef}
                onScroll={() => syncScroll("header")}
                className={`${theme === "dark" ? "bg-[#111]" : "bg-slate-100"} border-b border-white/5 overflow-hidden `}
              >
                <table className="w-full text-left text-[11px] table-fixed min-w-[800px]">
                  <TableHeader
                    columns={teamPreparedColumns}
                    theme={theme}
                  />
                </table>
              </div>

              {/* Teams body */}
              <div
                ref={bodyScrollRef}
                onScroll={() => syncScroll("body")}
                className="flex-1 min-h-0 overflow-auto custom-scrollbar"
              >
                <table className="w-full text-left text-[11px] table-fixed min-w-[800px] border-collapse">
                  <TableBody
                    players={filteredTeams}
                    columns={teamPreparedColumns}
                    locale={locale}
                    loading={teamsLoading}
                    onRowClick={handleToggleTeamMembers}
                    isRowExpanded={(team) => expandedTeamId === team.id}
                    expandedRowClassName={
                      theme === "dark" ? "bg-slate-900/40" : "bg-slate-50"
                    }
                    renderRowExpansion={(team) => {
                      const members = teamMembers[team.id] || [];
                      const isLoading = teamMembersLoading[team.id];

                      if (isLoading) {
                        return (
                          <div className="px-2 py-2 text-[10px] font-bold uppercase italic text-slate-500">
                            {locale.Table.NoData}
                          </div>
                        );
                      }

                      if (members.length === 0) {
                        return (
                          <div className="px-2 py-2 text-[10px] font-bold uppercase italic text-slate-500">
                            {locale.Table.NoData}
                          </div>
                        );
                      }

                      return (
                        <div className="flex flex-wrap gap-2 px-2 py-2">
                          {members.map((member, memberIndex) => (
                            <div
                              key={`${team.id}-${member.id}-${memberIndex}`}
                              className={`flex items-center gap-2 rounded-lg border px-2 py-1 ${
                                theme === "dark"
                                  ? "border-slate-700 bg-slate-800/70"
                                  : "border-slate-200 bg-white"
                              }`}
                            >
                              <span className="max-w-[14rem] truncate text-[11px] font-black italic">
                                {member.gameNickname || "N/D"}
                              </span>
                              <span className="text-[9px] font-bold uppercase text-slate-500">
                                {member.gameName || "—"}
                              </span>
                              <span className="text-[10px] font-black italic text-blue-500">
                                {member.rating ?? 0}
                              </span>
                            </div>
                          ))}
                        </div>
                      );
                    }}
                    rowClassName={(team) => {
                      if (Number(team.temp) === 1) {
                        return theme === "dark"
                          ? "bg-amber-500/10"
                          : "bg-amber-50";
                      }
                      if (Number(team.temp) === 2) {
                        return theme === "dark"
                          ? "bg-teal-500/10"
                          : "bg-teal-50";
                      }
                      return theme === "dark"
                        ? "bg-blue-500/10"
                        : "bg-blue-50";
                    }}
                  />
                </table>
              </div>
            </>
          ) : databaseMode === "notifications" ? (
            <>
              {/* Sent sets header */}
              <div
                ref={headerScrollRef}
                onScroll={() => syncScroll("header")}
                className={`${theme === "dark" ? "bg-[#111]" : "bg-slate-100"} border-b border-white/5 overflow-hidden`}
              >
                <table className="w-full text-left text-[11px] table-fixed min-w-[800px]">
                  <TableHeader
                    columns={sentSetPreparedColumns}
                    theme={theme}
                  />
                </table>
              </div>

              {/* Sent sets body */}
              <div
                ref={bodyScrollRef}
                onScroll={() => syncScroll("body")}
                className="flex-1 min-h-0 overflow-auto custom-scrollbar"
              >
                <table className="w-full text-left text-[11px] table-fixed min-w-[800px] border-collapse">
                  <TableBody
                    players={filteredSentSets}
                    columns={sentSetPreparedColumns}
                    locale={locale}
                    loading={sentSetsLoading}
                    rowClassName={(item) => {
                      const state = Number(item.state);
                      if (state === 1) {
                        return theme === "dark" ? "bg-amber-500/10" : "bg-amber-50";
                      }
                      if (state === 2) {
                        return theme === "dark" ? "bg-sky-400/10" : "bg-sky-50";
                      }
                      if (state === 3) {
                        return theme === "dark" ? "bg-green-500/10" : "bg-green-50";
                      }
                      return "";
                    }}
                  />
                </table>
              </div>
            </>
          ) : isMonitoringMode ? (
            <>
              {/* Monitoring header */}
              <div
                ref={headerScrollRef}
                onScroll={() => syncScroll("header")}
                className={`${theme === "dark" ? "bg-[#111]" : "bg-slate-100"} border-b border-white/5 overflow-hidden`}
              >
                <table className="w-full text-left text-[11px] table-fixed min-w-[800px]">
                  <TableHeader
                    columns={monitoringPreparedColumns}
                    theme={theme}
                  />
                </table>
              </div>

              {/* Monitoring body */}
              <div
                ref={bodyScrollRef}
                onScroll={() => syncScroll("body")}
                className="flex-1 min-h-0 overflow-auto custom-scrollbar"
              >
                <table className="w-full text-left text-[11px] table-fixed min-w-[800px] border-collapse">
                  <TableBody
                    players={filteredMonitoring}
                    columns={monitoringPreparedColumns}
                    locale={locale}
                    loading={monitoringLoading}
                  />
                </table>
              </div>
            </>
          ) : (
            <div className="flex flex-1 min-h-0 items-center justify-center">
              <EmptyState
                icon={Search}
                title={locale.Table.NoData}
                description={locale.Table.NoDataAccordingFilters}
              />
            </div>
          )}
        </div>
      </div>

      {/* Modal windows */}
      <TeamModal
        isOpen={teamModal.open}
        onClose={() => setTeamModal({ open: false, team: null })}
        onSave={handleSaveTeam}
        team={teamModal.team}
        locale={locale}
        logoLocale={scoreboardLocale}
        logoOptions={logoOptions}
        reloadLogos={reloadLogos}
        themeClasses={themeClasses}
        theme={theme}
        loading={teamSaving}
      />
      <ConfirmModal
        isOpen={Boolean(teamDeleteTarget)}
        onClose={() => setTeamDeleteTarget(null)}
        onConfirm={handleDeleteTeam}
        loading={teamDeleteLoading}
        title={locale.TeamDeleteTitle}
        message={locale.TeamDeleteMessage.replace(
          "%v",
          teamDeleteTarget?.name ?? "",
        )}
        confirmLabel={locale.TeamDeleteConfirm}
        icon={Trash2}
        theme={theme}
        themeClasses={themeClasses}
      />
      <ConfirmModal
        isOpen={teamResetOpen}
        onClose={() => setTeamResetOpen(false)}
        onConfirm={handleResetTeamRating}
        loading={teamResetLoading}
        title={locale.TeamResetTitle}
        message={locale.TeamResetMessage}
        confirmLabel={locale.TeamResetConfirm}
        icon={RotateCcw}
        theme={theme}
        themeClasses={themeClasses}
      />
      <ConfirmModal
        isOpen={Boolean(sentSetDeleteTarget)}
        onClose={() => setSentSetDeleteTarget(null)}
        onConfirm={handleDeleteSentSet}
        loading={sentSetDeleteLoading}
        title={locale.SentSetDeleteTitle}
        message={locale.SentSetDeleteMessage.replace(
          "%v",
          sentSetDeleteTarget?.setId ?? "",
        )}
        confirmLabel={locale.SentSetDeleteConfirm}
        icon={Trash2}
        theme={theme}
        themeClasses={themeClasses}
      />
      <AddParticipantChoiceModal
        isOpen={isAddChoiceOpen}
        onClose={() => setIsAddChoiceOpen(false)}
        onManual={handleManualAddFromChoice}
        onImport={handleImportFromChoice}
        title={locale.AddField}
        manualLabel={locale.AddButton.Label}
        importLabel={locale.AddButton.ImportFile.Label}
        importDisabled={!hasStartggOAuthSelected}
        importDisabledHint={locale.ImportRequiresStartgg}
        themeClasses={themeClasses}
      />
      <ParticipantContactsPopover
        anchorRect={contactsPopover?.anchorRect}
        accounts={
          contactsPopover
            ? participantContacts[contactsPopover.participantId] ?? []
            : []
        }
        group={contactsPopover?.group ?? "messenger"}
        onClose={() => setContactsPopover(null)}
        theme={theme}
        themeClasses={themeClasses}
        locale={locale}
      />

      <ParticipantModal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        onSave={handleSaveParticipant}
        participantData={editingParticipant}
        teams={teams}
        activeFilter={activeFilter}
        locale={locale.AddButton}
        themeClasses={themeClasses}
        loading={modalLoading}
      />
      <ParticipantActionModal
        isOpen={isActionModalOpen}
        onClose={() => setIsActionModalOpen(false)}
        onConfirm={handleConfirmAction}
        actionType={actionModalType}
        participantData={selectedParticipantForAction}
        currentGame={selectedGame}
        loading={actionLoading}
        locale={locale}
        theme={theme}
        themeClasses={themeClasses}
      />
      <ImportFileModal
        isOpen={isImportModalOpen}
        onClose={() => {
          setIsImportModalOpen(false);
          setImportedFilePath(null);
          setImportFileType(null);
          setImportGameName("-");
        }}
        onConfirm={handleConfirmFileImport}
        filePath={importFilePath}
        fileType={importFileType}
        gameName={importGameName}
        gameOptions={participantGameOptions}
        onGameNameChange={setImportGameName}
        theme={theme}
        activeFilter={activeFilter}
        locale={locale.AddButton.ImportFile}
        themeClasses={themeClasses}
      />
      <ProgressModal
        isOpen={isProgressModalOpen}
        status={importStatus}
        progress={importProgress}
        title={locale.AddButton.ImportFile.LoadingImportFileModalWindows.StatusInProcess}
        message={importMessage}
        closeButtonLabel={
          locale.AddButton.ImportFile.LoadingImportFileModalWindows.CloseButtonLabel
        }
        themeClasses={themeClasses}
        onClose={() => {
          setIsProgressModalOpen(false);
          setImportError(null);
          setImportResult(null);

          setTimeout(() => {
            fetchData(false);
          }, 100);
        }}
      />
    </PanelTemplate>
  );
};

export default DatabasePlate;
