> Edition 12 adds **Search vault files (up to 5 excerpts)** and a local Browser Companion. See `BROWSER_AND_MEMORY_GUIDE.md` for updated instructions and limits. The original three sharing choices remain.

> Inherited Edition 9 or earlier documentation. For Canvas and database changes in Edition 10, see `CANVAS_DATABASE_GUIDE.md`; that guide supersedes older limitations and menu labels.

# AI assistant — Vault Edition 9

## Connect once, change whenever needed

Open **Ask AI → Connections**. Select a provider, enter its model identifier and
API key, then choose **Save & chat**. The application does not guess a model name.
Use the identifier provided by your API service. Local loopback servers may be
used without a key when their configuration permits it.

A connection name is generated from the provider and model when you leave the
name blank. Use **Advanced options** to change that name, the full endpoint, or
the maximum output tokens. The default output limit remains 2048. Custom
protocol presets reveal the endpoint field automatically; previously saved
custom endpoints and nondefault limits also reveal Advanced options.

Use the **Connection** dropdown to switch saved profiles. **+ New** creates a new
connection; **Remove** deletes a saved connection from this PC but does not revoke
the provider's API key. Up to 40 profiles remain supported. The last selected
saved connection is remembered by name. A prompt protects unsaved connection
edits when changing profiles or closing the assistant.

**Show / Hide** temporarily reveals the key in the setup field. Switching pages,
loading a profile or starting a request masks it again.

## Ask a question

1. Open **Chat** and type your question in the box at the bottom.
2. Choose **Share with AI**: nothing except your question (the default), the current
   note including unsaved text, or up to five matching saved notes.
3. Select **Review request**. The answer area displays the destination, model,
   system instructions and request text. Reviewing does not make a network call.
4. Select **Send to provider** to approve and transmit that reviewed request.

Editing the question, scope or connection invalidates the previous review. The
button returns to Review request. There is no redundant confirmation dialog after
Send to provider: that button is the explicit approval. **Test connection** still
requires a separate confirmation and may incur a provider charge.

The optional previous-exchange checkbox includes the previous question and answer.
It is off by default. This is not a full persistent conversation database. Chat
state is cleared when the assistant window closes unless you save the answer as a
note draft. Answers are not trusted evidence and should be checked.

Use **Stop** to cancel a running request. Cancellation cannot guarantee that a
provider stops processing or charging for an already received request.

**Save as note** creates an editable draft, not an automatic write. Save that draft
in the note editor to keep it. Existing unsaved editor changes are protected.
**More → Copy answer** copies the last answer; **More → Clear this chat** clears the
in-memory session, not your notes or stored profiles.

## Existing network and storage behavior retained

The provider presets, protocol adapters, request validation, timeout, response
parsing and encrypted-profile storage code are unchanged from Edition 6.

Presets in the shipped source include OpenAI, Anthropic Claude, Google Gemini,
OpenRouter, DeepSeek, Groq, Mistral AI, Ollama, and two OpenAI-compatible variants.
This is a statement about included adapters, not a guarantee that every current
provider model or endpoint is compatible. No live provider calls were tested in
this build. Use the editable endpoint and the correct protocol for your service.

Cloud endpoints require HTTPS. HTTP is accepted only for loopback servers. The
assistant does not execute tools, edit files, delete notes, or send the whole vault
automatically. Matching-note selection remains keyword-based, not semantic search.
No credentials are in this ZIP, the source, or the portable vault.

Saved credentials continue to use Windows user-scoped encryption at
`%LOCALAPPDATA%\SecondMemory\ai-profiles.dpapi`. The ordinary application
preferences contain the selected connection's name only, not its API key.
The existing encrypted-profile format and location are unchanged. Windows
credential operations were compiled but could not be exercised in this Linux
build environment. Keys usually need to be entered again when moving to another
Windows account or computer. Provider billing and privacy policies still apply.
