import { describe, expect, it } from "vitest";
import { LatestFrameBuffer } from "./latest-frame-buffer";

describe("LatestFrameBuffer", () => {
  it("keeps only the newest frame while a previous frame is decoding", () => {
    const frames = new LatestFrameBuffer<string>();
    frames.push("frame-1");
    expect(frames.take()).toBe("frame-1");
    frames.push("frame-2");
    frames.push("frame-3");
    expect(frames.take()).toBe("frame-3");
    expect(frames.hasPending).toBe(false);
  });

  it("returns no frame when the buffer is empty", () => {
    const frames = new LatestFrameBuffer<string>();
    expect(frames.take()).toBeNull();
  });
});
