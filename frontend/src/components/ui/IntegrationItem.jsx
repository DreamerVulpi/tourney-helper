import React from "react";

const IntegrationItem = ({ item }) => {
  return (
    <div
      className={`flex items-center gap-2 w-full min-w-0 ${
        item.disabled ? "opacity-70" : ""
      }`}
    >
      <div className="flex min-w-0 flex-1 flex-col leading-tight">
        <span className="truncate">{item.label}</span>
        {item.usedIn && (
          <span className="truncate text-[8px] font-black uppercase italic text-red-500/90">
            {item.usedIn}
          </span>
        )}
      </div>

      {item.needsReauth && (
        <span
          className="ml-auto shrink-0 text-[8px] font-black uppercase italic text-orange-500"
          title={item.status || "Expired"}
        >
          {item.status || "Expired"}
        </span>
      )}
    </div>
  );
};

export default IntegrationItem;
