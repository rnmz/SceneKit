export type IconName =
  | "text"
  | "image"
  | "button"
  | "panel"
  | "dialogue"
  | "eye"
  | "eyeOff"
  | "lock"
  | "unlock"
  | "plus"
  | "minus"
  | "undo"
  | "redo"
  | "export"
  | "import"
  | "sun"
  | "moon"
  | "fit"
  | "trash"
  | "copy"
  | "up"
  | "down"
  | "upload"
  | "reset"
  | "close"
  | "play"
  | "warning";

export const ICON_PATHS: Record<IconName, string> = {
  text: "M5 5h14M12 5v14M8 19h8",
  image: "M4 5h16v14H4zM4 16l5-5 4 4 3-3 4 4M15.5 8.5a.6.6 0 1 0 .01 0",
  button: "M4 8h16v8H4zM8 12h8",
  panel: "M4 5h16v14H4z",
  dialogue: "M4 6h16v10H9l-4 3V6zM8 10h8M8 13h5",
  eye: "M2 12s4-6 10-6 10 6 10 6-4 6-10 6S2 12 2 12zM12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6z",
  eyeOff: "M3 3l18 18M10.6 6.2A10 10 0 0 1 22 12s-1.5 2.3-4 4M6.3 7.3C3.8 9 2 12 2 12s4 6 10 6c1.6 0 3-.4 4.2-1",
  lock: "M6 11h12v9H6zM9 11V8a3 3 0 0 1 6 0v3",
  unlock: "M6 11h12v9H6zM9 11V8a3 3 0 0 1 5.5-1.7",
  plus: "M12 5v14M5 12h14",
  minus: "M5 12h14",
  undo: "M9 7L4 12l5 5M4 12h9a6 6 0 0 1 6 6",
  redo: "M15 7l5 5-5 5M20 12h-9a6 6 0 0 0-6 6",
  export: "M12 4v11M8 8l4-4 4 4M5 15v4h14v-4",
  import: "M12 15V4M8 11l4 4 4-4M5 15v4h14v-4",
  sun: "M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.5 1.5M17.5 17.5L19 19M19 5l-1.5 1.5M6.5 17.5L5 19",
  moon: "M20 14.5A8.5 8.5 0 1 1 9.5 4a7 7 0 0 0 10.5 10.5z",
  fit: "M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5",
  trash: "M4 7h16M9 7V4h6v3M7 7l1 13h8l1-13M10 11v6M14 11v6",
  copy: "M9 9h11v11H9zM5 15H4V4h11v1",
  up: "M12 19V5M6 11l6-6 6 6",
  down: "M12 5v14M6 13l6 6 6-6",
  upload: "M12 16V5M8 9l4-4 4 4M5 19h14",
  reset: "M4 12a8 8 0 1 0 2.3-5.7M4 4v4h4",
  close: "M6 6l12 12M18 6L6 18",
  play: "M7 5l12 7-12 7z",
  warning: "M12 4l9 16H3zM12 10v5M12 18v.01",
};
