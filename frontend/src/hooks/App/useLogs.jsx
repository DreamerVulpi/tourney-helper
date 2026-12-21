import { useState } from "react";
import { GetLogs } from "../../../wailsjs/go/application/App.js"

function log(log) {
    return {
        time: log.time || "",
        source: log.source || "",
        msg: log.msg || "",
        type: (log.type || "info").toLowerCase(),
        location: log.location || "",
    };
}


export function createLoadLogs(setLogs) {
    return async function loadLogs() {
        try {
            const logs = await GetLogs();
            setLogs(
                logs
                    .map(log)
                    .filter((l) => l.type !== "debug")
                    .reverse()
            );
        } catch (err) {
            console.error("Failed to load logs:", err)
        }
    };
}
