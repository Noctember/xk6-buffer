/**
 * @module buffer
 */
export as namespace buffer;

export declare class Buffer {
  constructor(size: number);

  toArrayBuffer(): ArrayBuffer;

  writeInt(n: number): void;

  writeString(str: String): void;
}
