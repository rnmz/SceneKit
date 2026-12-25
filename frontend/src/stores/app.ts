import { createWailsBridge } from "../bridge/wails";
import { createWorkspaceStore } from "./workspace";

export const useWorkspaceStore = createWorkspaceStore(createWailsBridge());
