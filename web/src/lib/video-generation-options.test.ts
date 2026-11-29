import assert from "node:assert/strict";
import { test } from "node:test";
import { formatVideoResolutionLabel, normalizeVideoResolution, runningHubVideoResolution, videoDimensionsForRatioAndResolution, videoResolutionComparisonKey } from "./video-generation-options";

test("workflow megapixel tiers survive selection without becoming pixel dimensions", () => {
    for (const value of ["0.4", "0.9", "2.0"]) {
        assert.equal(normalizeVideoResolution(value), value);
        assert.equal(formatVideoResolutionLabel(value), `${value} MP`);
        assert.equal(videoResolutionComparisonKey(value), value);
        assert.equal(videoDimensionsForRatioAndResolution("16:9", value), undefined);
    }
});

test("RunningHub system previews match node 252's resolution table", () => {
    const protocol = "runninghub-workflow-video";
    for (const [tier, width, height] of [
        ["480p", 864, 480],
        ["0.5", 864, 480],
        ["720p", 1280, 736],
        ["1080P", 1920, 1088],
        ["2.0", 1920, 1088],
    ] as const) {
        assert.deepEqual(videoDimensionsForRatioAndResolution("16:9", tier, protocol), { width, height });
        assert.deepEqual(videoDimensionsForRatioAndResolution("9:16", tier, protocol), { width: height, height: width });
    }
    assert.deepEqual(["480p", "0.5", "0.4", "720", "0.9", "2k", "2.0", "1.5"].map(runningHubVideoResolution), ["480p", "480p", "480p", "720p", "720p", "1080p", "1080p", ""]);
    assert.equal(videoDimensionsForRatioAndResolution("adaptive", "1080p", protocol), undefined);
    assert.equal(videoDimensionsForRatioAndResolution("16:9", "4k", protocol), undefined);
});

test("pixel presets and opaque channel enums keep their existing meaning", () => {
    for (const [value, normalized, label] of [
        ["480p", "480", "480P"],
        ["720", "720", "720P"],
        ["2K", "1440", "2K"],
        ["4k", "2160", "4K"],
        ["768p竖", "768p竖", "768P竖"],
    ]) {
        assert.equal(normalizeVideoResolution(value), normalized);
        assert.equal(formatVideoResolutionLabel(value), label);
    }
    assert.deepEqual(videoDimensionsForRatioAndResolution("16:9", "720p"), { width: 1280, height: 720 });
    assert.deepEqual(videoDimensionsForRatioAndResolution("9:16", "768p竖"), { width: 768, height: 1366 });
});
