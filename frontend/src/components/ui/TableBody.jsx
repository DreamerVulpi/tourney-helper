import React from "react";
import { Search } from "lucide-react";
import { EmptyState } from "./EmptyState";

function TableBodyBase({
  players,
  columns,
  locale,
  onRowClick,
  rowClassName,
  rowKey,
  compactEmpty = false,
  dense = false,
  rowProps,
  emptyPaddingClass = "p-12",
  isRowExpanded,
  renderRowExpansion,
  expandedRowClassName,
}) {
  const totalSize = columns.reduce(
    (sum, column) => sum + column.size,
    0
  );

  const getRowKey = (player, index) => {
    if (typeof rowKey === "function") return rowKey(player, index);
    return player.id ?? index;
  };

  return (
    <tbody>
      {players.length > 0 ? (
        players.map((player, index) => {
          const expanded =
            typeof isRowExpanded === "function" && isRowExpanded(player);

          return (
            <React.Fragment key={getRowKey(player, index)}>
              <tr
                {...(rowProps ? rowProps(player, index) : {})}
                onClick={
                  onRowClick
                    ? (event) => {
                        if (
                          event.target.closest?.(
                            "button, a, input, select, textarea, [data-row-click-ignore]",
                          )
                        ) {
                          return;
                        }
                        onRowClick(player);
                      }
                    : undefined
                }
                className={`
                  hover:bg-blue-600/5
                  transition-colors
                  align-middle
                  ${onRowClick ? "cursor-pointer" : ""}
                  ${rowClassName ? rowClassName(player) : ""}
                  ${
                    index !== players.length - 1 && !expanded
                      ? "border-b border-white/5"
                      : ""
                  }
                `}
              >
                {columns.map((column) => {
                  const extraTdClass =
                    typeof column.tdClassName === "function"
                      ? column.tdClassName(player)
                      : column.tdClassName;
                  return (
                    <td
                      key={column.key}
                      className={`${dense ? "p-0.5" : "p-1"} ${extraTdClass || ""}`}
                      style={{
                        width: `${(column.size / totalSize) * 100}%`,
                        ...(column.tdStyle || {}),
                      }}
                    >
                      {column.render(player)}
                    </td>
                  );
                })}
              </tr>
              {expanded && renderRowExpansion ? (
                <tr className={expandedRowClassName || ""}>
                  <td
                    colSpan={columns.length}
                    className="border-b border-white/5 px-3 pb-3 pt-0"
                  >
                    {renderRowExpansion(player)}
                  </td>
                </tr>
              ) : null}
            </React.Fragment>
          );
        })
      ) : (
        <tr>
            <td
                colSpan={columns.length}
                className={
                    compactEmpty
                        ? "p-2 text-center text-[10px] font-black uppercase italic text-slate-500"
                        : `${emptyPaddingClass} text-center`
                }
            >
                {compactEmpty ? (
                    locale.Table.NoData
                ) : (
                    <EmptyState
                        icon={Search}
                        title={locale.Table.NoData}
                        description={locale.Table.NoDataAccordingFilters}
                    />
                )}
            </td>
        </tr>
      )}
    </tbody>
  );
}

export const TableBody = React.memo(TableBodyBase);