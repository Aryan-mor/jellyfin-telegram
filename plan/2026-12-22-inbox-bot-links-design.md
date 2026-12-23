# Design: inbox bot opens Telegram file links

Date: 2026-12-22

## Intent

A person already talks to the library bots in private: send a video, then a TMDB id, and the file is added. They also get news-channel posts whose payload is a bot deep link such as `https://t.me/news_movie17_bot?start=F_WJoGZW0Ryop-ZQAwR8kEqRlL`. Today that link is refused as "no TMDB id". They want the same private chat to open the link the way news channels do, hand them the file, and only then offer to index a video.

## Goals

- In the existing private chat with a pool bot, accept a pasted bot deep link.
- Accept a forwarded news post and take the start links out of its text, hidden text-urls, and URL buttons, the same way news channels do (`tguser.StartURLs`).
- Open each link with the signed-in account and the in-process `telegram-file-resolver`, the same engine news channels already use.
- Deliver every document the resolver copied, not only videos.
- Stage the file in the existing library channel, have the same bot forward it to the requester, then delete the staging post.
- If the delivered file is a video, put a glass (inline) button under it: ask whether to index it. Yes starts the current TMDB talk. No leaves the file with the person and does not touch the library.
- Keep the current path: a video sent directly still asks for a TMDB id at once.

## Non-goals

- A separate manager bot, library search, or source commands (`plan/manager-bot.md`).
- A second staging channel.
- Changing how news channels auto-copy into the library.
- Indexing without the person asking.
- Photos that are not documents. Delivery is Telegram documents, which is what `tguser.PostFrom` already reads.

## Anti-goals

- Leaving a staging video in the library channel long enough for the indexer or intake to treat it as a real library post.
- Indexing a file because it sat in the channel during delivery.
- Letting a bot try to message another bot. Telegram does not allow that.

## Constraints

- Only a signed-in user account can open `t.me/<bot>?start=…`. The pool bots cannot.
- File references belong to the account that received them. The user account receives the file in Saved Messages. A pool bot can read the file only after it is posted in the library channel, which every pool bot already reads.
- `newsfeed.Resolver.Open` today drops anything that is not a video and errors with `the bot finished without a video`. Inbox delivery needs every document.
- `tgpool.Private` today carries only `Text` and `Video`. It does not carry text-url entities or button URLs, so a forwarded news post can hide its link.
- `SendPrivate` sends text and buttons only. Delivery needs the bot to copy a channel document into the private chat, with buttons on videos.
- `ForwardSaved` copies Saved Messages into the library channel and does not return the new channel message ids.
- Default `SYNC_INTERVAL_SECONDS` is 60. Intake also passes about once a minute when `SIGNED_LIBRARY` is on. A staging post with a year or episode in its name is matchable and would be indexed if it is still there, or queued as raw.
- With `SIGNED_LIBRARY` off, the indexer adds matchable videos. With it on, intake queues unsigned raw videos.
- The resolver engine is shared with news channels. One signed-in account, Telegram flood limits, `ErrSlowDown`.
- Who may talk to the bots stays the current rule: signed-in accounts plus `BOT_ALLOW`. Anyone else still gets silence.
- Bot replies stay English, like the rest of `internal/botinbox/texts.go`.

## Approaches

1. **Extend the existing inbox chat (chosen).** Same bots, same allow list, reuse the news resolver, stage in the library channel the person already has.
2. **Manager bot from `plan/manager-bot.md`.** Separate bot, staging channel, search, commands. Larger than this request.
3. **User account DMs the file to the person, skip the channel.** The person asked for channel then forward then delete, and the bot is the one they are talking to.

## Decisions the person made

- Links and forwarded posts are handled in the same private chat they already use for videos.
- Delivery uses the existing library channel: put the file there, forward it to the requester, delete it from the channel.
- After a video arrives, a glass button asks whether to index it. Yes asks for the TMDB link, then the current naming flow.
- Approach 1.
- A link or forwarded post a person sends to the bot has the highest priority. News-channel work waits until those inbox requests are done.

## Flow

1. Allowed person pastes a start link, or forwards a post.
2. If the message holds one or more start links, those links are the job. A forwarded post that also has a video still follows the links when any start link is present.
3. If there is no start link and the message is a video, the current "send video, then TMDB" talk runs unchanged.
4. If there is no start link and no video, the current text rules run (TMDB id, help, and so on).
5. The bot answers at once that it is opening the link. Resolve runs off the talk loop, because opening a bot can take longer than the current one-minute answer timeout. If another inbox resolve is already running, this job waits in that person's queue (max 3) or is refused if the queue is full.
6. Pin one signed-in account for the job: the requester's session if that user id is signed in, otherwise any free session. Inbox work outranks news. If news is in the middle of opening one link, that one link finishes, then the inbox job runs before news opens the next link. News posts still waiting in the news queue stay waiting. For each distinct start link, in the order found: that account's resolver opens it; copies land in its Saved Messages; each document is forwarded from that same account into the library channel; the channel message id is held so indexer and intake skip it; the bot that received the request copies that channel message to the person; a video copy gets the index button; the channel staging message is deleted and the hold is released. A failed link or file is reported and the rest still run.
7. If the person presses the index button, that private video becomes a waiting draft and the bot asks for a TMDB id or link, then the current settle/publish path. The later library post is a new channel message made by `PostPrivate`, not the deleted staging post.
8. If they ignore the button, nothing is indexed.

## Hold and delete

Staging in the library channel is what the person asked for. Sync and intake can run while the file is there, so skip cannot depend on deleting fast enough.

- As soon as the staging message id is known, record it as held.
- Indexer `Sync` / `add` and intake `observe` / `one` skip a held message id. A held file is not added to the catalog, not written as `.strm`, and not queued as raw.
- After the bot has copied the file to the person, delete the staging message and drop the hold.
- If delete fails, keep the hold and retry delete. A leftover held post stays out of the library.
- On startup, held ids that are still in the channel are deleted, then released. Held ids whose messages are already gone are released.
- Holds live in the catalog so a restart does not forget them.

Caption marker is not required if the hold is in place before the next sync. The hold is the rule. Delete is cleanup.

## Link reading

- Pasted text: `tguser.StartURLs` / `CanonicalStart`, including `t.me`, `telegram.me`, `telegram.dog`, and `tg://resolve?domain=&start=`.
- Forwarded posts: also text-url entities and inline URL buttons, same as `browse.go`.
- `Private` grows the extra URLs. Catch-up already reads full messages. Short updates that carry only text still work for a pasted link.
- If a forward arrives with no start link, say that no bot link was found. Telegram sometimes strips buttons on forward; that is a miss, not a crash.
- Several links in one message: open each, deliver every file, one status message updated as it goes. A failed link does not cancel the rest.
- Several files from one link: deliver all of them. Each video gets its own index button. A failed file does not cancel the rest.

## Resolver and account

- Reuse the engine started in `startNews`. If there is no signed-in account or the engine did not start, tell the person that a signed-in account is required.
- Add an open path that returns every document `PostFrom` accepts, including non-video files. News channels keep using the video-only `Open`.
- One inbox resolve at a time, sharing the account with news. Inbox requests outrank news: queued news links wait until inbox jobs are done. An in-flight news open is not aborted; the next news link waits. `ErrSlowDown` and flood waits are shown to the person; do not spin.
- Saved Messages copies stay. The person did not ask to clean those.
- If the source forbids forwards and the copy into the channel fails, tell the person.

## Index button

- One button: ask whether to index this video. Ignoring it means no. Callback carries the private message id of the copy the bot sent, bound to that user so a forwarded keyboard does nothing for anyone else.
- Pressing it answers the callback, recalls that private video, and asks for TMDB if the caption does not already name the title. Then the current `settle` path.
- Non-video documents are delivered with no index button.
- Direct videos sent by the person still ask for TMDB immediately. Only files that arrived through a link wait for the button.

## Failures

- No account: say so.
- Resolver error, bot sent no file, slow down: say so, do not index.
- Channel forward or copy-to-user fails: say so, delete any staging post that was made, release the hold.
- Person not allowed: silence, same as today.

## Calls made here

- English bot text, matching the current inbox.
- Deliver every document, not only videos. Index button only on videos.
- Several links and several files: do all of them.
- Start links win over a video on the same forwarded message.
- Share the news resolver engine.
- Hold staging message ids in the catalog; do not add a second channel.
- Leave Saved Messages copies in place.
- Direct video send keeps today's immediate TMDB ask.
- Queue resolve off the talk loop; one inbox resolve at a time.
- A second link or forward while a resolve is running is queued, at most 3 waiting jobs per person. The bot says it is waiting. A fourth is refused with a short busy line. The queue is in memory; a restart drops waiting jobs and the person can send again.
- The account that opens the link is the requester's own signed-in session when that Telegram user id is signed in here; otherwise any free signed-in session. `Open` and `ForwardSaved` stay on that same account for the whole job, because file references belong to the account that received Saved Messages.
- Inbox and news do not open links in parallel on the same account. Inbox has priority: news that is queued waits. News that is already opening one link finishes that link, then inbox runs.
- The index prompt is one Yes button. Ignoring it means no. There is no No button.
- If one link or one file fails after others already arrived, keep going with the rest and say which one failed.

## Left to the builder

- Exact English sentences, as long as they say what happened.
- How `ForwardSaved` (or a sibling) returns the new channel message ids.
- How the bot copies a channel document to a user and later reads that private video for indexing.
- Catalog table or state key for held ids.
- Tests with fakes: pasted link, forwarded post with a button URL, hold skips indexer and intake, delete after copy, index button then TMDB, refused stranger, missing account.

## Verification

- `gofmt` on edited Go files, `go test` on touched packages, `graphify update .`.
- Live: paste the example start link to a pool bot, receive the file, see the button on a video, press yes, send a TMDB link, see the title in the library. Forward a news post with a hidden or button link and get the file. Confirm the staging post is gone from the channel and did not appear in Jellyfin before the yes.
