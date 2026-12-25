/** Plain text: the page, the structured data and llms.txt all use it. The
 * first sentence answers the question by itself. */
export const FAQ: { question: string; answer: string }[] = [
  {
    question: "What is Mascut?",
    answer:
      "Mascut is a free desktop app that turns an idea, a script or a voice recording into a fast, funny explainer video. It writes the script, reads it aloud, finds a picture for every sentence and cuts each shot to the words. You get a timeline you can edit, not a locked file.",
  },
  {
    question: "Is Mascut free?",
    answer:
      "Yes, Mascut is free to download and use. The AI part runs on your own account with Claude Code, Codex, Antigravity or OpenCode, and OpenCode has free models. A free voice runs on your computer. ElevenLabs and Sarvam voices are optional and use your own key.",
  },
  {
    question: "Which AI agents work with Mascut?",
    answer:
      "Mascut works with Claude Code, Codex, Antigravity and OpenCode. It uses the agent already installed and signed in on your computer, so it needs no key and never sees your password. You need one for scripts, shot plans and changes in the chat. Editing by hand and exporting work without.",
  },
  {
    question: "Does Mascut run on Windows, Linux and Mac?",
    answer:
      "Mascut runs on Windows 10 and 11, Ubuntu 22.04 or newer, Fedora and Arch, on 64-bit Intel and AMD computers. There is no Mac version yet.",
  },
  {
    question: "How long does it take to make a video?",
    answer:
      "Count on 10 to 20 minutes of work for each minute of video. Most of that time Mascut works alone. It stops twice for your approval, at the script and at the plan of shots, before it downloads anything.",
  },
  {
    question: "Can I use my own voice?",
    answer:
      "Yes, you can record the narration yourself. Mascut finds the exact time of every word, removes echo and noise, and can shorten long pauses. The pictures move along with their words.",
  },
  {
    question: "Can I change the video after the AI has made it?",
    answer:
      "Yes, everything stays editable. Move, split and restyle things on the timeline, or type a change like “make the title yellow” in the AI chat. You see the list of changes before you apply them, and one undo takes them back.",
  },
  {
    question: "Can I make my own character?",
    answer:
      "Yes, describe a character in a sentence or give Mascut a drawing. The AI gives it 17 moods, from proud to crying, and its mouth follows the sounds of the voice. Milo, the character on this page, is included.",
  },
  {
    question: "Where do the pictures come from, and may I publish them?",
    answer:
      "Pictures come from Openverse, Wikimedia, GIPHY and other sources, or from your own files. Mascut notes the source, author and licence of each file and writes the credits for your description. It marks files with an unknown licence. Whether you may publish those is for you to check.",
  },
  {
    question: "Are my videos uploaded anywhere?",
    answer:
      "No, projects and finished videos stay on your computer, and Mascut never posts anything. What you ask the AI goes to the agent you chose, under your own account with it.",
  },
  {
    question: "Is Mascut open source?",
    answer:
      "Yes. Mascut's code is on GitHub under the MIT licence, so you can read it, change it and build the app yourself. Fonts and other parts by other people keep their own licences.",
  },
];
