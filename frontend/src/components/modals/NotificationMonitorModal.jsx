import React from "react";
import { AlertTriangle, Clock3, Database, EyeOff, Monitor, Server } from "lucide-react";
import { Modal } from "./Modal.jsx";
import { HelpHint } from "../ui/HelpHint.jsx";
import { useMailingMonitor } from "../../hooks/NotificationSystemPanel/useMailingMonitor.jsx";
import { formatDuration } from "../../utils/NotificationSystemPanel.jsx/formatDuration.jsx";

const BLUE = {
  iconColor: "text-blue-500",
  borderClass: "border-blue-500/20 bg-blue-500/10",
};
const GREEN = {
  iconColor: "text-green-500",
  borderClass: "border-green-500/20 bg-green-500/10",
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
      className={`flex items-center gap-3 p-4 rounded-xl border ${design.borderClass}`}
    >
      <Icon className={`${design.iconColor} flex-shrink-0`} size={28} />
      <div className="text-sm uppercase font-black italic tracking-tight">
        {title}
      </div>
      {children}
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

  if (!isOpen) return null;

  const channels = Array.isArray(snapshot?.channels) ? snapshot.channels : [];
  const dataSource = snapshot?.dataSource ?? {};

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
    <div className="p-6 max-h-[70vh] overflow-y-auto space-y-5">
      {/* Tournament data source */}
      <div className="space-y-2">
        <Header
          title={`${locale.DataSourceLabel}${
            dataSource.platform ? ` · ${dataSource.platform}` : ""
          }`}
          icon={Database}
          design={GREEN}
        />
        <div className="grid grid-cols-2 lg:grid-cols-3 gap-x-6 gap-y-1 px-2">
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

      {/* Delivery channels */}
      <div className="space-y-2">
        <Header
          title={locale.DeliveryChannelsLabel}
          icon={Server}
          design={BLUE}
        />

        {channels.length === 0 ? (
          <div className="px-2 py-6 text-center text-sm opacity-50">
            {locale.NoChannelsLabel}
          </div>
        ) : (
          <div className="overflow-x-auto rounded-xl border border-slate-500/20">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-[10px] uppercase opacity-60">
                  <th className="px-3 py-2 whitespace-nowrap">{locale.TableChannel}</th>
                  <th className="px-3 py-2 whitespace-nowrap">{locale.TableStatus}</th>
                  <th className="px-3 py-2 whitespace-nowrap">{locale.TableLimitPerMinute}</th>
                  <th className="px-3 py-2 whitespace-nowrap">{locale.TableLimitPerSecond}</th>
                  <th className="px-3 py-2 whitespace-nowrap">{locale.TableSent}</th>
                  <th className="px-3 py-2 whitespace-nowrap">{locale.TableSuccess}</th>
                  <th className="px-3 py-2 whitespace-nowrap">{locale.TableAverageTime}</th>
                  <th className="px-3 py-2 whitespace-nowrap">{locale.TableEta}</th>
                </tr>
              </thead>
              <tbody>
                {channels.map((channel) => {
                  const metrics = channel.metrics ?? {};
                  return (
                    <tr
                      key={channel.ref ?? `${channel.platform}-${channel.slot}`}
                      className="border-t border-slate-500/10"
                    >
                      <td className="px-3 py-2 font-bold whitespace-nowrap">
                        {channel.label ??
                          `${channel.platform} #${(channel.slot ?? 0) + 1}`}
                      </td>
                      <td className="px-3 py-2 whitespace-nowrap">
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
                      <td className="px-3 py-2 whitespace-nowrap">
                        {metrics.Current?.MessageAttemptsLastMinute ?? 0}/
                        {channel.limits?.MessagesPerMinute ?? 0}
                      </td>
                      <td className="px-3 py-2 whitespace-nowrap">
                        {metrics.Current?.RequestAttemptsLastSecond ?? 0}/
                        {channel.limits?.RequestPerSecond ?? 0}
                      </td>
                      <td className="px-3 py-2 whitespace-nowrap">
                        {channel.sent ?? 0}/{channel.total ?? 0}
                      </td>
                      <td
                        className={`px-3 py-2 font-bold whitespace-nowrap ${rateColor(
                          metrics.Totals?.MessageSuccessRate ?? 0,
                        )}`}
                      >
                        {formatRate(metrics.Totals?.MessageSuccessRate)}%
                      </td>
                      <td className="px-3 py-2 whitespace-nowrap">
                        {metrics.Totals?.MessageDuration?.AverageMs ?? 0}{" "}
                        {locale.Ms}
                      </td>
                      <td className="px-3 py-2 whitespace-nowrap">
                        {metrics.EstimateRemainingMs
                          ? formatDuration(metrics.EstimateRemainingMs, locale)
                          : "—"}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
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
            <span className="text-[10px] font-bold normal-case not-italic tracking-normal text-amber-500">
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
      showCloseButton={false}
      width="max-w-7xl"
      headerRight={headerRight}
    />
  );
};

export default NotificationMonitorModal;
