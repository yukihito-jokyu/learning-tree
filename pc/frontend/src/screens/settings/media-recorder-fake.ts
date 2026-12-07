// 声の画面の録音のフックのテストで使う、MediaRecorder の手書きの差し替え。テストのファイルが vi.stubGlobal で置く

// MediaRecorder の代わり。止めると、録った中身（文字の "voice"）を dataavailable で渡してから stop を知らせる
export const recorders: FakeMediaRecorder[] = [];
export const recorded = "voice";
let recorderMime = "audio/mp4";

export function recordAs(mime: string) {
  recorderMime = mime;
}

export class FakeMediaRecorder extends EventTarget {
  readonly mimeType = recorderMime;
  state: "inactive" | "recording" = "inactive";

  constructor(_stream: unknown) {
    super();
    recorders.push(this);
  }

  start() {
    this.state = "recording";
  }

  stop() {
    this.state = "inactive";
    const data = Object.assign(new Event("dataavailable"), { data: new Blob([recorded], { type: this.mimeType }) });
    this.dispatchEvent(data);
    this.dispatchEvent(new Event("stop"));
  }
}

export function resetRecorders() {
  recorders.length = 0;
  recorderMime = "audio/mp4";
}
