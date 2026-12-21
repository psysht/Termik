declare module '@novnc/novnc' {
  export interface RFBOptions {
    credentials?: {
      username?: string;
      password?: string;
      target?: string;
    };
    shared?: boolean;
    wsProtocols?: string[];
  }

  export default class RFB {
    constructor(target: HTMLElement, url: string, options?: RFBOptions);
    viewOnly: boolean;
    scaleViewport: boolean;
    resizeSession: boolean;
    clipViewport: boolean;
    background: string;
    focusOnClick: boolean;
    disconnect(): void;
    sendCtrlAltDel(): void;
    sendCredentials(credentials: { password?: string; username?: string }): void;
    clipboardPasteFrom(text: string): void;
    addEventListener(type: string, listener: (e: CustomEvent<any>) => void): void;
    removeEventListener(type: string, listener: (e: CustomEvent<any>) => void): void;
  }
}
