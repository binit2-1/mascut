// One place that talks to the Go side, so views stay simple.
export * as Api from "../../wailsjs/go/main/App";
export {
  agent,
  gui,
  media,
  plan,
  project,
  publish,
  theme,
  transcript,
  update,
  validate,
  voice,
} from "../../wailsjs/go/models";

export function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}
