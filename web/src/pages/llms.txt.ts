import type { APIRoute } from "astro";
import { FAQ } from "../data/faq";
import { DESCRIPTION, REPO, SYSTEMS, VERSION } from "../data/site";

/** The page in plain Markdown, for AI assistants (https://llmstxt.org). */
export const GET: APIRoute = ({ site }) =>
  new Response(`# Mascut

> ${DESCRIPTION}

- Current version: ${VERSION}
- Price: free
- Systems: ${SYSTEMS.map((s) => s.needs).join("; ")}. No Mac version yet.
- AI agents: Claude Code, Codex, Antigravity, OpenCode

## Links

- [Website](${site}): features, install steps and common questions
- [Downloads](${REPO}/releases/latest): files for every system
- [Install guide](${REPO}/blob/main/INSTALL.md): each system, connecting an AI, problems and fixes
- [Guide](${REPO}/blob/main/docs/GUIDE.md): the app and every command of the \`mascut\` tool
- [Source code](${REPO})

## Install

${SYSTEMS.map((s) => `### ${s.name}\n\n${s.needs}. File: ${s.url}\n\n${s.steps.map((t, i) => `${i + 1}. ${t.text}${t.code ? `\n\n\`\`\`bash\n${t.code}\n\`\`\`` : ""}`).join("\n")}`).join("\n\n")}

## Questions

${FAQ.map((f) => `### ${f.question}\n\n${f.answer}`).join("\n\n")}
`);
