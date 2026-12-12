import React, { useState } from "react";
import { AlertTriangle, ChevronLeft, ChevronRight, Clock3, Database, EyeOff, Monitor, Server, UserX } from "lucide-react";
import PlatformChip from "../ui/PlatformChip.jsx";
import { SentSetTimeChip } from "../ui/SentSetChips.jsx";
import { DeclineActorButton } from "../ui/DeclineActorButton.jsx";
import { Modal } from "./Modal.jsx";
import { HelpHint } from "../ui/HelpHint.jsx";
import { useMailingMonitor } from "../../hooks/NotificationSystemPanel/useMailingMonitor.jsx";
import { useAppStore } from "../../store/useAppStore";
import { OpenURL } from "../../../wailsjs/go/application/App.js";
import { formatDuration } from "../../utils/NotificationSystemPanel.jsx/formatDuration.jsx";

const BLUE = {
  iconColor: "text-blue-500",
  borderClass: "border-blue-500/20 bg-blue-500/10",
};
const GREEN = {
  iconColor: "text-green-500",
  borderClass: "border-green-500/20 bg-green-500/10",
};
const RED = {
  iconColor: "text-red-500",
  borderClass: "border-red-500/20 bg-red-500/10",
};

function rateColor(value) {
  if (value >= 85) return "text-green-500";
  if (value >= 65) return "text-yellow-500";
  return "text-red-500";
}

function statusColor(status) {
  switch (status) {
    case "error":
      return "text-red-500";
    case "starting":
      return "text-amber-500";
    default:
      return "text-green-500";
  }
}

function statusLabel(locale, status) {
  switch (status) {
    case "error":
      return locale.StatusError;
    case "starting":
      return locale.StatusStarting;
    case "running":
      return locale.StatusRunning;
    default:
      return status;
  }
}

function formatRate(value) {
  if (typeof value !== "number" || Number.isNaN(value)) return "0.0";
  return value.toFixed(1);
}

function Metric({ label, value, valueClass = "font-bold" }) {
  return (
    <div className="flex text-sm justify-between gap-4">
      <span className="opacity-50">{label}</span>
      <span className={valueClass}>{value}</span>
    </div>
  );
}

function Header({ title, icon, design, children }) {
  const Icon = icon;
  return (
    <div
      className={`flex items-center gap-3 px-4 py-3 rounded-xl border ${design.borderClass}`}
    >
      <Icon className={`${design.iconColor} flex-shrink-0`} size={28} />
      <div className="text-sm uppercase font-black italic tracking-tight">
        {title}
      </div>
      {children}
    </div>
  );
}

const PAGE_SIZE = 2;

function Pagination({ page, totalPages, onPrev, onNext }) {
  if (totalPages <= 1) return null;
  const buttonClass =
    "flex h-6 w-6 items-center justify-center rounded-md border border-slate-500/30 text-slate-400 transition-colors hover:bg-slate-500/10 disabled:cursor-not-allowed disabled:opacity-30";
  return (
    <div className="ml-1 flex items-center gap-1">
      <button
        type="button"
        onClick={onPrev}
        disabled={page <= 0}
        aria-label="Previous page"
        className={buttonClass}
      >
        <ChevronLeft size={13} />
      </button>
      <span className="min-w-[1.75rem] text-center text-[10px] font-black tabular-nums text-slate-400">
        {page + 1}/{totalPages}
      </span>
      <button
        type="button"
        onClick={onNext}
        disabled={page >= totalPages - 1}
        aria-label="Next page"
        className={buttonClass}
      >
        <ChevronRight size={14} />
      </button>
    </div>
  );
}

const NotificationMonitorModal = ({
  isOpen,
  onClose,
  isStartedSending,
  onHide,
  debugMode = false,
  locale,
  themeClasses,
  layer,
}) => {
  const snapshot = useMailingMonitor(isOpen);
  const lang = useAppStore((state) => state.lang);
  const theme = useAppStore((state) => state.theme);
  const [declinePage, setDeclinePage] = useState(0);
  const [channelPage, setChannelPage] = useState(0);

  if (!isOpen) return null;

  const channels = Array.isArray(snapshot?.channels) ? snapshot.channels : [];
  const declines = Array.isArray(snapshot?.declines) ? snapshot.declines : [];
  const dataSource = snapshot?.dataSource ?? {};

  const declinePages = Math.max(1, Math.ceil(declines.length / PAGE_SIZE));
  const safeDeclinePage = Math.min(declinePage, declinePages - 1);
  const visibleDeclines = declines.slice(
    safeDeclinePage * PAGE_SIZE,
    (safeDeclinePage + 1) * PAGE_SIZE,
  );
  const channelPages = Math.max(1, Math.ceil(channels.length / PAGE_SIZE));
  const safeChannelPage = Math.min(channelPage, channelPages - 1);
  const visibleChannels = channels.slice(
    safeChannelPage * PAGE_SIZE,
    (safeChannelPage + 1) * PAGE_SIZE,
  );
  const declinePlaceholders = Math.max(0, PAGE_SIZE - visibleDeclines.length);
  const channelPlaceholders = Math.max(0, PAGE_SIZE - visibleChannels.length);

  const headerRight = (
    <div className="flex items-center gap-3 text-xs font-semibold">
      <div className="flex items-center gap-2">
        <Clock3 size={16} className="text-blue-500" />
        <h2 className="text-sm font-black uppercase italic tracking-tight">
          {!snapshot || snapshot.estimateRemainingMs === 0
            ? locale.WaitingCycle
            : `${locale.TimeRemains} ~${formatDuration(
                snapshot.estimateRemainingMs ?? 0,
                locale,
              )}`}
        </h2>
      </div>
      {onHide && (
        <button
          type="button"
          onClick={onHide}
          title={locale.HideMonitor}
          aria-label={locale.HideMonitor}
          className="p-2 rounded-lg text-slate-500 hover:text-blue-500 hover:bg-blue-500/10 transition-colors"
        >
          <EyeOff size={18} />
        </button>
      )}
    </div>
  );

  const content = (
    <div className="p-4 space-y-3">
      {/* Data source + declines */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-3 items-start">
        <div className="space-y-1.5 lg:col-span-1 min-w-0">
          <Header
            title={`${locale.DataSourceLabel}${
              dataSource.platform ? ` · ${dataSource.platform}` : ""
            }`}
            icon={Database}
            design={GREEN}
          />
          <div className="grid grid-cols-1 gap-y-1 px-2">
            <Metric
              label={locale.LimitRequestPerMinute}
              value={`${dataSource.metrics?.Current?.RequestAttemptsLastMinute ?? 0}/${
                dataSource.limits?.RequestPerMinute ?? 0
              }`}
            />
            <Metric
              label={locale.TotalSuccessSent}
              value={dataSource.metrics?.Totals?.RequestSuccess ?? 0}
              valueClass="font-bold text-green-500"
            />
            <Metric
              label={locale.TotalAttemptsSent}
              value={dataSource.metrics?.Totals?.RequestsAttempts ?? 0}
            />
            <Metric
              label={locale.SuccessRate}
              value={`${formatRate(
                dataSource.metrics?.Totals?.RequestSuccessRate,
              )}%`}
              valueClass={`font-bold ${rateColor(
                dataSource.metrics?.Totals?.RequestSuccessRate ?? 0,
              )}`}
            />
            <Metric
              label={locale.AverageTime}
              value={`${dataSource.metrics?.Totals?.RequestDuration?.AverageMs ?? 0} ${locale.Ms}`}
            />
          </div>
          {dataSource.metrics?.State?.LastError && (
            <div className="flex items-start gap-2 px-2 text-xs text-red-500">
              <AlertTriangle size={14} className="mt-0.5 shrink-0" />
              <span className="break-all">{dataSource.metrics.State.LastError}</span>
            </div>
          )}
        </div>

        <div className="space-y-1.5 lg:col-span-2 min-w-0">
          <Header
            title={locale.DeclinesLabel}
            icon={UserX}
            design={RED}
          >
            <Pagination
              page={safeDeclinePage}
              totalPages={declinePages}
              onPrev={() => setDeclinePage(Math.max(0, safeDeclinePage - 1))}
              onNext={() =>
                setDeclinePage(Math.min(declinePages - 1, safeDeclinePage + 1))
              }
            />
          </Header>
          <div className="overflow-hidden rounded-xl border border-red-500/20">
            <div className="overflow-x-auto">
            <table className="w-full text-sm text-left">
                <thead>
                  <tr className="text-left text-[10px] uppercase opacity-60">
                    <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableSetID}</th>
                    <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableDeliveryMethod}</th>
                    <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableNickname}</th>
                    <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableReceivedAt}</th>
                  </tr>
                </thead>
                <tbody>
                  {visibleDeclines.map((decline, index) => {
                    const slug = decline.tournamentSlug || "";
                    const isStartgg = String(decline.tournamentPlatform || "").toLowerCase() === "startgg";
                    const href = isStartgg && slug
                      ? `https://www.start.gg/${slug}/set/${decline.setId}`
                      : "";
                    const slot = String(decline.deliveryRef || "").includes(":")
                      ? Number(String(decline.deliveryRef).split(":")[1])
                      : NaN;
                    return (
                      <tr
                        key={`${decline.setId}-${decline.deliveryRef}-${decline.side}-${index}`}
                        className="border-t border-slate-500/10"
                      >
                        <td className="px-3 py-1.5 font-mono font-black tabular-nums whitespace-nowrap">
                          <div className="flex items-center gap-1.5">
                            {href ? (
                              <button
                                type="button"
                                onClick={() => OpenURL(href)}
                                className="text-blue-500 hover:text-blue-400 underline decoration-blue-500/40"
                              >
                                {decline.setId}
                              </button>
                            ) : (
                              <span>{decline.setId}</span>
                            )}
                            {decline.isDebug && (
                              <span className="rounded border border-amber-500/30 bg-amber-500/10 px-1 py-0.5 text-[8px] text-amber-500">
                                {locale.DebugDeclineLabel}
                              </span>
                            )}
                          </div>
                        </td>
                        <td className="px-3 py-1.5 whitespace-nowrap">
                          <div className="flex items-center gap-1">
                            <PlatformChip platform={decline.deliveryMethod} kind="delivery" />
                            {Number.isFinite(slot) && (
                              <span className="text-[10px] opacity-60 font-bold">#{slot + 1}</span>
                            )}
                          </div>
                        </td>
                        <td
                          className="px-3 py-1.5 text-left whitespace-nowrap"
                          title={decline.participantNickname || undefined}
                        >
                          <div className="flex min-w-0 items-center gap-2">
                            <span
                              className={`block max-w-[12rem] truncate ${
                                theme === "light"
                                  ? "text-black"
                                  : "text-slate-300"
                              }`}
                            >
                              {decline.participantNickname || "N/D"}
                            </span>
                            <DeclineActorButton
                              actor={decline}
                              locale={locale}
                              themeClasses={themeClasses}
                            />
                          </div>
                        </td>
                        <td className="px-3 py-1.5 whitespace-nowrap">
                          <SentSetTimeChip value={decline.receivedAt} lang={lang} />
                        </td>
                      </tr>
                    );
                  })}
                  {Array.from({ length: declinePlaceholders }).map((_, index) => (
                    <tr key={`decline-placeholder-${index}`} className="border-t border-slate-500/10">
                      {visibleDeclines.length === 0 && index === 0 ? (
                        <td colSpan={4} className="px-3 py-1.5 text-center text-sm opacity-50">
                          {locale.NoDeclinesLabel}
                        </td>
                      ) : (
                        <>
                          <td className="px-3 py-1.5">&nbsp;</td>
                          <td className="px-3 py-1.5">&nbsp;</td>
                          <td className="px-3 py-1.5">&nbsp;</td>
                          <td className="px-3 py-1.5">&nbsp;</td>
                        </>
                      )}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      {/* Delivery channels */}
      <div className="space-y-1.5">
        <Header
          title={locale.DeliveryChannelsLabel}
          icon={Server}
          design={BLUE}
        >
          <Pagination
            page={safeChannelPage}
            totalPages={channelPages}
            onPrev={() => setChannelPage(Math.max(0, safeChannelPage - 1))}
            onNext={() =>
              setChannelPage(Math.min(channelPages - 1, safeChannelPage + 1))
            }
          />
        </Header>

        <div className="overflow-hidden rounded-xl border border-slate-500/20">
          <div className="overflow-x-auto">
          <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-[10px] uppercase opacity-60">
                  <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableChannel}</th>
                  <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableStatus}</th>
                  <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableLimitPerMinute}</th>
                  <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableLimitPerSecond}</th>
                  <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableSent}</th>
                  <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableSuccess}</th>
                  <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableAverageTime}</th>
                  <th className="px-3 py-1.5 whitespace-nowrap">{locale.TableEta}</th>
                </tr>
              </thead>
              <tbody>
                {visibleChannels.map((channel) => {
                  const metrics = channel.metrics ?? {};
                  return (
                    <tr
                      key={channel.ref ?? `${channel.platform}-${channel.slot}`}
                      className="border-t border-slate-500/10"
                    >
                      <td className="px-3 py-1.5 font-bold whitespace-nowrap">
                        {channel.label ??
                          `${channel.platform} #${(channel.slot ?? 0) + 1}`}
                      </td>
                      <td className="px-3 py-1.5 whitespace-nowrap">
                        <div className="flex items-center gap-1.5">
                          <span
                            className={`font-black uppercase italic text-xs ${statusColor(
                              channel.status,
                            )}`}
                          >
                            {statusLabel(locale, channel.status)}
                          </span>
                          {channel.lastError && (
                            <HelpHint
                              hint={{
                                Title: locale.LastErrorLabel,
                                Text: channel.lastError,
                              }}
                              themeClasses={themeClasses}
                              className="!text-red-500 hover:!text-red-400"
                              icon={AlertTriangle}
                              iconSize={14}
                            />
                          )}
                        </div>
                      </td>
                      <td className="px-3 py-1.5 whitespace-nowrap">
                        {metrics.Current?.MessageAttemptsLastMinute ?? 0}/
                        {channel.limits?.MessagesPerMinute ?? 0}
                      </td>
                      <td className="px-3 py-1.5 whitespace-nowrap">
                        {metrics.Current?.RequestAttemptsLastSecond ?? 0}/
                        {channel.limits?.RequestPerSecond ?? 0}
                      </td>
                      <td className="px-3 py-1.5 whitespace-nowrap">
                        {channel.sent ?? 0}/{channel.total ?? 0}
                      </td>
                      <td
                        className={`px-3 py-1.5 font-bold whitespace-nowrap ${rateColor(
                          metrics.Totals?.MessageSuccessRate ?? 0,
                        )}`}
                      >
                        {formatRate(metrics.Totals?.MessageSuccessRate)}%
                      </td>
                      <td className="px-3 py-1.5 whitespace-nowrap">
                        {metrics.Totals?.MessageDuration?.AverageMs ?? 0}{" "}
                        {locale.Ms}
                      </td>
                      <td className="px-3 py-1.5 whitespace-nowrap">
                        {metrics.EstimateRemainingMs
                          ? formatDuration(metrics.EstimateRemainingMs, locale)
                          : "—"}
                      </td>
                    </tr>
                  );
                })}
                {Array.from({ length: channelPlaceholders }).map((_, index) => (
                  <tr key={`channel-placeholder-${index}`} className="border-t border-slate-500/10">
                    {visibleChannels.length === 0 && index === 0 ? (
                      <td colSpan={8} className="px-3 py-1.5 text-center text-sm opacity-50">
                        {locale.NoChannelsLabel}
                      </td>
                    ) : (
                      <>
                        <td className="px-3 py-1.5">&nbsp;</td>
                        <td className="px-3 py-1.5">&nbsp;</td>
                        <td className="px-3 py-1.5">&nbsp;</td>
                        <td className="px-3 py-1.5">&nbsp;</td>
                        <td className="px-3 py-1.5">&nbsp;</td>
                        <td className="px-3 py-1.5">&nbsp;</td>
                        <td className="px-3 py-1.5">&nbsp;</td>
                        <td className="px-3 py-1.5">&nbsp;</td>
                      </>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  );

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title={
        <span className="inline-flex flex-wrap items-center gap-2">
          <span>{locale.Title}</span>
          {debugMode && (
            <span className="text-sm font-black uppercase italic tracking-tight text-amber-500">
              {locale.DebugModeNotice}
            </span>
          )}
        </span>
      }
      icon={Monitor}
      iconColor="blue"
      children={content}
      themeClasses={themeClasses}
      layer={layer}
      position="content"
      fill
      showCloseButton={false}
      width="max-w-none"
      headerRight={headerRight}
      scrollBarClass="flex-1 min-h-0 overflow-y-auto"
      cardClassName="h-full !rounded-[2.5rem] flex flex-col"
    />
  );
};

export default NotificationMonitorModal;
