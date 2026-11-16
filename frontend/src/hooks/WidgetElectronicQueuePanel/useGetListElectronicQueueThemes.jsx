import { useEffect, useState } from "react";
import { GetListElectronicQueueThemes } from "../../../wailsjs/go/application/App.js";

const DEFAULT_THEMES = [
  { value: "default", label: "Default" },
  { value: "startgg", label: "StartGG" },
];

export function useGetListElectronicQueueThemes() {
  const [themes, setThemes] = useState(DEFAULT_THEMES);

  useEffect(() => {
    let cancelled = false;

    async function load() {
      try {
        const list = await GetListElectronicQueueThemes();
        if (!list || list.length === 0) {
          if (!cancelled) setThemes(DEFAULT_THEMES);
          return;
        }

        const options = list.map((name) => ({
          value: name,
          label: formatThemeLabel(name),
        }));

        options.sort((a, b) => {
          if (String(a.value).toLowerCase() === "default") return -1;
          if (String(b.value).toLowerCase() === "default") return 1;
          return a.value.localeCompare(b.value);
        });

        if (!cancelled) setThemes(options);
      } catch (err) {
        console.error("Failed to load electronic queue themes:", err);
        if (!cancelled) setThemes(DEFAULT_THEMES);
      }
    }

    load();

    return () => {
      cancelled = true;
    };
  }, []);

  return themes;
}

function formatThemeLabel(name) {
  return String(name)
    .split(/[-_]/)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}
