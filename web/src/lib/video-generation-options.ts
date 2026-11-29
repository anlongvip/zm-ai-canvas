export const VIDEO_DURATION_OPTIONS = [6, 9, 10, 15] as const;
export const VIDEO_RESOLUTION_OPTIONS = [480, 720, 1080, 1440, 2160] as const;
export const VIDEO_RESOLUTION_CAPABILITY_OPTIONS = VIDEO_RESOLUTION_OPTIONS.map((value) => `${value}p`);
export const VIDEO_DURATION_MIN = 1;

export function normalizeVideoDuration(value: string | number | undefined) {
    const seconds = Math.floor(Number(value) || VIDEO_DURATION_OPTIONS[0]);
    return String(Math.max(VIDEO_DURATION_MIN, seconds));
}

export function normalizeVideoResolution(value: string | number | undefined) {
    const raw = String(value || "").trim();
    const token = raw.toLowerCase();
    if (!token) return "";
    if (token === "low") return "480";
    if (token === "auto" || token === "medium" || token === "high") return "720";
    if (token === "2k") return "1440";
    if (token === "4k") return "2160";
    // Decimal workflow tiers are megapixels, not a pixel short edge.
    if (/^\d+\.\d+$/.test(token)) return raw;
    const resolution = Number(token.replace(/p$/i, ""));
    if (Number.isFinite(resolution) && resolution > 0) return String(Math.floor(resolution));
    // Channel-declared values are opaque enums, not necessarily numeric tiers.
    // Preserve them verbatim so values such as `768p竖` remain selectable and
    // can be sent back to the provider without being collapsed to 720p.
    return raw;
}

export function runningHubVideoResolution(value: string | number | undefined) {
    const token = String(value ?? "")
        .trim()
        .toLowerCase();
    switch (token) {
        case "480":
        case "480p":
        case "0.4":
        case "0.5":
        case "low":
            return "480p";
        case "720":
        case "720p":
        case "0.9":
            return "720p";
        case "1080":
        case "1080p":
        case "2k":
        case "2.0":
            return "1080p";
        default:
            return "";
    }
}

export function normalizeVideoResolutionValue(value: string | number | undefined): string {
    return normalizeVideoResolution(value) || "720";
}

export function isVideoResolutionMatch(selected: string | undefined, target: string | undefined) {
    const s = String(selected || "")
        .trim()
        .toLowerCase()
        .replace(/p$/i, "");
    const t = String(target || "")
        .trim()
        .toLowerCase()
        .replace(/p$/i, "");
    if (!s && !t) return true;
    if (s === t) return true;
    if ((s === "2k" || s === "1440") && (t === "2k" || t === "1440")) return true;
    if ((s === "4k" || s === "2160") && (t === "4k" || t === "2160")) return true;
    if ((s === "768" || s === "768p") && (t === "768" || t === "768p")) return true;
    if ((s === "1080" || s === "1080p") && (t === "1080" || t === "1080p")) return true;
    if ((s === "720" || s === "720p") && (t === "720" || t === "720p")) return true;
    if ((s === "480" || s === "480p") && (t === "480" || t === "480p")) return true;
    return false;
}

export function videoResolutionComparisonKey(value: string | number | undefined) {
    const raw = String(value || "").trim();
    if (!raw) return "";
    const normalized = normalizeVideoResolution(raw);
    return /^\d+$/.test(normalized) ? `${normalized}p` : normalized.toLowerCase();
}

export function formatVideoResolutionLabel(value: string | number | undefined) {
    const raw = String(value || "").trim();
    if (!raw) return "";
    const normalized = normalizeVideoResolution(raw);
    if (/^\d+\.\d+$/.test(normalized)) return `${normalized} MP`;
    if (normalized === "1440" || normalized.toLowerCase() === "2k") return "2K";
    if (normalized === "2160" || normalized.toLowerCase() === "4k") return "4K";
    if (/^\d+$/.test(normalized)) return `${normalized}P`;
    return normalized.replace(/^(\d+)p/i, "$1P");
}

const runningHubMegapixels = new Map<string, number>([
    ["480p", 0.4],
    ["720p", 0.9],
    ["1080p", 2],
]);

export function videoDimensionsForRatioAndResolution(ratio: string | undefined, resolution: string | number | undefined, systemProtocol?: string) {
    const ratioMatch = String(ratio || "")
        .trim()
        .toLowerCase()
        .replace("×", "x")
        .match(/^(\d+(?:\.\d+)?)(?::|x)(\d+(?:\.\d+)?)$/);
    if (!ratioMatch) return undefined;

    const ratioWidth = Number(ratioMatch[1]);
    const ratioHeight = Number(ratioMatch[2]);
    if (!Number.isFinite(ratioWidth) || !Number.isFinite(ratioHeight) || ratioWidth <= 0 || ratioHeight <= 0) return undefined;

    const aspect = ratioWidth / ratioHeight;
    if (systemProtocol === "runninghub-workflow-video") {
        const megapixels = runningHubMegapixels.get(runningHubVideoResolution(resolution));
        if (megapixels === undefined) return undefined;
        // Node 252 budgets 1024² pixels per MP and rounds both edges to the nearest 32 pixels.
        const pixels = megapixels * 1024 ** 2;
        return { width: Math.round(Math.sqrt(pixels * aspect) / 32) * 32, height: Math.round(Math.sqrt(pixels / aspect) / 32) * 32 };
    }

    const normalizedResolution = normalizeVideoResolution(resolution);
    if (/^\d+\.\d+$/.test(normalizedResolution)) return undefined;
    const resolutionMatch = normalizedResolution.match(/^(\d+)(?:p)?/i);
    const shortEdge = Number(resolutionMatch?.[1]);
    if (!Number.isFinite(shortEdge) || shortEdge <= 0) return undefined;

    if (aspect >= 1) return { width: evenDimension(shortEdge * aspect), height: shortEdge };
    return { width: shortEdge, height: evenDimension(shortEdge / aspect) };
}

function evenDimension(value: number) {
    return Math.max(2, Math.round(value / 2) * 2);
}
