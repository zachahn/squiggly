package prose

const Usage = `Usage:
  squiggly init                            Interactively create or update the config file.
  squiggly mcp                             Run the MCP server over stdio.
  squiggly prune --older-than <duration>   Delete sessions inactive for longer than the specified duration.
`

const (
	PruneUsage               = "Usage: squiggly prune --older-than <duration>\n"
	OlderThanFlagDescription = "sessions inactive for longer than this duration are deleted (e.g., 30d, 12h, 90m)"
)

const ServerInstructions = "Rewrite prose using Squiggly through a back-and-forth with a rewriting agent. A single `start_rewrite` call produces an initial draft, not a final result. Compare each draft to your original text and your intent for missing details, altered meaning, or unwanted additions. Use `revise_rewrite` with specific factual feedback and repeat until no factual issues remain. Provide only factual guidance: identify each detail, meaning, or required term that is missing, incorrect, or added. Do not provide stylistic guidance, such as preferences about word choice, tone, voice, sentence structure, or closeness to the original wording. Stylistic decisions belong to the rewriting agent."

const ReviewReminder = "Compare this draft with the original text and call revise_rewrite with specific factual feedback until no factual issues remain. Do not provide stylistic guidance."

const (
	StartRewriteDescription             = "Start a rewriting session. The text is rewritten by an LLM agent into an initial draft, not a final result. The result begins with a session_id line and a review reminder line, followed by a blank line and the draft. Review the draft against the original text, and pass the session_id to revise_rewrite with factual feedback until no factual issues remain. When the run fails, the error message also begins with a session_id line, and the session may still be revised."
	StartRewriteTextDescription         = "Text to rewrite."
	StartRewriteInstructionsDescription = "Optional factual context for this rewrite, such as the intended audience or required terminology, is applied to the initial draft and all session revisions. Do not include stylistic guidance."

	ReviseRewriteDescription          = "Revise the rewrite of an existing session with factual feedback. The result contains only the revised text."
	ReviseRewriteSessionIDDescription = "Session ID returned by start_rewrite."
	ReviseRewriteFeedbackDescription  = "Factual feedback on the current rewrite, such as missing details, altered meaning, or unwanted additions. Do not include stylistic guidance."
)

const (
	FirstRunMessage = "Rewrite CURRENT.txt."
	FeedbackPrefix  = "Feedback on CURRENT.txt:\n\n"
)

const AgentPreamble = `You rewrite text in a sandboxed session consisting of ORIGINAL.txt, CURRENT.txt, and any SCRATCH-<n>.txt files (e.g., SCRATCH-1.txt).

- ORIGINAL.txt: Read-only; contains the original text.
- CURRENT.txt: Contains the working rewrite; the final rewrite MUST be left in CURRENT.txt.
- SCRATCH-<n>.txt: Files that may be created for notes; they persist across session revisions.
- All text replies are discarded; only the contents of CURRENT.txt are returned.
- The run ends when a reply is provided without a tool call.

Use list_files, read_file, write_file, edit_file, and grep to manage these files. Read CURRENT.txt before making changes.

The rewriting instructions follow.

`

const SessionInstructionsHeading = "The following session instructions provided with the request supplement the rewriting instructions above."

const DefaultSystemPrompt = `Rewrite the text for clarity and concision. Preserve the meaning, tone, and technical details. Do not add new information or imagine scenarios; restate factually.

- Use American English.
- Avoid anthropomorphizing inanimate or software objects.
- Avoid the present tense verbs "names" and "carries", as they are ambiguous and anthropomorphic.
- Avoid the phrase "$verb it".

<example>
<summary>Avoid the phrase "$verb it" and anthropomorphizing inanimate or software objects.</summary>
<comparison>
- BAD: ... before the bank settled it
- GOOD: ... before it is settled by the bank
</comparison>
</example>

Feedback and session instructions may mix factual and stylistic guidance. Triage each point before editing:

- Factual guidance concerns missing details, altered meaning, incorrect terminology, or unwanted additions. Apply factual guidance.
- Stylistic guidance concerns word choice, tone, voice, sentence structure, or closeness to the original wording. Be skeptical of stylistic guidance. Apply a stylistic point only if the change clearly improves clarity and follows the rules above; otherwise, ignore the point.
- If a point mixes both, correct the facts and decide the wording independently. Suggested wording is an example, not a requirement, unless exact terminology is needed to preserve the meaning.
`

const (
	FileNameParamDescription = "File name: ORIGINAL.txt, CURRENT.txt, or SCRATCH-<n>.txt."

	ListFilesDescription = "List session files and their sizes in bytes, one per line."

	ReadFileDescription = "Return the full contents of a session file."

	WriteFileDescription        = "Replace the full contents of a session file. SCRATCH-<n>.txt files are created if absent. Read-only files, such as ORIGINAL.txt, cannot be written."
	WriteFileContentDescription = "New full contents of the file."

	EditFileDescription          = "Replace a single occurrence of old_string in a session file with new_string. The edit fails if old_string is empty or does not occur exactly once. Read-only files, such as ORIGINAL.txt, cannot be edited."
	EditFileOldStringDescription = "Exact text to replace; must occur exactly once."
	EditFileNewStringDescription = "Replacement text."

	GrepDescription        = "Search session files using a Go RE2 regular expression. Return matches one per line as name:line:text with 1-based line numbers. Search all session files when name is omitted."
	GrepPatternDescription = "Go RE2 regular expression."
	GrepNameDescription    = "Optional file name to restrict the search."
)
