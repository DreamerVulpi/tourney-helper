import { useEffect, useState } from "react";
import { useAppStore } from "../../store/useAppStore";

function calculateScale(width) {
    if (width >= 3840) return 1.4; // 4K
    if (width >= 2560) return 1.2; // 2K
    if (width >= 1920) return 1.0; // 1080p
    if (width >= 1280) return 0.85; // 720p
    return 0.80
}

function normalizeUiScale(value) {
    const numeric = Number(value);
    if (!Number.isFinite(numeric) || numeric <= 0) return 1;
    return Math.min(1.4, Math.max(0.8, numeric));
}

export function useScale() {
    const uiScale = useAppStore((s) =>
        normalizeUiScale(s.settings?.UiScale ?? s.settings?.uiScale ?? 1)
    );
    const [scale, setScale] = useState(1);

    useEffect(() => {
        const handleResize = () => {
            const newScale = calculateScale(window.innerWidth) * uiScale;
            setScale(newScale);
            document.documentElement.style.fontSize = `${16 * newScale}px`; // default font size ui
        };

        window.addEventListener("resize", handleResize);
        handleResize();

        return () => window.removeEventListener("resize", handleResize);
    }, [uiScale]);

    return scale;
}
