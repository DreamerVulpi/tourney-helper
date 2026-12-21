import {
  Send,
  Database,
  GitFork,
  Swords,
  ListOrdered,
  Settings,
} from "lucide-react";

export const LOG_SOURCE = {
  notifications: "sending-notifications",
  dataStorage: "data-storage",
  bracket: "bracket-widget",
  scoreboard: "scoreboard-widget",
  electronicQueue: "electronic-queue-widget",
  system: "system",
};

export const LOG_SOURCE_ICONS = {
  [LOG_SOURCE.notifications]: Send,
  [LOG_SOURCE.dataStorage]: Database,
  [LOG_SOURCE.bracket]: GitFork,
  [LOG_SOURCE.scoreboard]: Swords,
  [LOG_SOURCE.electronicQueue]: ListOrdered,
  [LOG_SOURCE.system]: Settings,
};

export const LOG_TAB_SOURCE = {
  notifications: { source: LOG_SOURCE.notifications, kind: "tool" },
  dbPlayers: { source: LOG_SOURCE.dataStorage, kind: "tool" },
  widgetBracket: { source: LOG_SOURCE.bracket, kind: "widget" },
  widgetScoreboard: { source: LOG_SOURCE.scoreboard, kind: "widget" },
  widgetElectronicQueue: {
    source: LOG_SOURCE.electronicQueue,
    kind: "widget",
  },
};
