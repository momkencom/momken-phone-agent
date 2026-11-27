/** A one-slot frame buffer: slow decoders never accumulate stale screen frames. */
export class LatestFrameBuffer<T> {
  private pending: T | null = null;

  get hasPending(): boolean {
    return this.pending !== null;
  }

  push(frame: T): void {
    this.pending = frame;
  }

  take(): T | null {
    const frame = this.pending;
    this.pending = null;
    return frame;
  }
}
