import {Buffer} from "k6/x/buffer";
import {b64encode} from "k6/encoding";

export default function () {
  const buffer = new Buffer(12);
  buffer.writeInt(5);
  buffer.writeString("h")
  console.log(b64encode(buffer.toArrayBuffer()))
}
