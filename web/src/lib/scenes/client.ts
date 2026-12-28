// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { createClient } from '@connectrpc/connect';
import {
	WebService,
	type WebListScenesRequest,
	type WebListPublishedScenesRequest,
	type WebWatchSceneRequest,
	type WebCreateSceneRequest,
	type WebExportSceneRequest,
	type WebEndSceneRequest,
	type WebPauseSceneRequest,
	type WebResumeSceneRequest,
	type WebMuteSceneRequest,
	type WebSetSceneNotifyPrefRequest,
	type WebInviteToSceneRequest,
	type WebKickFromSceneRequest,
	type WebTransferOwnershipRequest,
	type WebLeaveSceneRequest,
	type WebStartScenePublishRequest,
	type WebCastPublishSceneVoteRequest,
	type WebWithdrawScenePublishRequest,
	type WebGetPublishedSceneRequest,
} from '#lib/connect/holomush/web/v1/web_pb.ts';
import { transport } from '#lib/transport.ts';

/** Singleton Connect client for the web client scenes layer. */
export const client = createClient(WebService, transport);

/**
 * Lists the scenes the given character participates in (owned, member,
 * observer). characterId identifies which alt to query; sessionId is the
 * per-alt comms_hub session from ensureSession().
 * Returns the CharacterSceneInfo array plus the character's persisted global
 * notify preference (default true) so the workspace renders both the per-scene
 * mute state (CharacterSceneInfo.muted) and the global-notify toggle on reload.
 */
export async function listMyScenes(sessionId: string, characterId: string) {
	const res = await client.webListMyScenes({ sessionId, characterId });
	return { scenes: res.scenes, globalNotifyEnabled: res.globalNotifyEnabled };
}

/**
 * Fetches full scene metadata for one scene on behalf of the given character.
 * Returns the SceneInfo (participants/observers populated once .8.25 lands).
 * sessionId is the per-alt comms_hub session from ensureSession().
 */
export async function getScene(sessionId: string, characterId: string, sceneId: string) {
	const res = await client.webGetScene({ sessionId, characterId, sceneId });
	return res.scene;
}

/**
 * Lists scenes visible to the authenticated player — the board view.
 * Pass characterId to narrow to scenes for a specific alt.
 */
export async function listScenes(
	sessionId: string,
	opts: Partial<Pick<WebListScenesRequest, 'characterId' | 'limit' | 'offset' | 'tags'>> = {},
) {
	const res = await client.webListScenes({
		sessionId,
		characterId: opts.characterId ?? '',
		limit: opts.limit ?? 0,
		offset: opts.offset ?? 0,
		tags: opts.tags ?? [],
	});
	return res.scenes;
}

/**
 * Adds the character as an observer on the given scene.
 * Returns the resulting ParticipantInfo so callers can update role state.
 */
export async function watchScene(
	sessionId: string,
	opts: Pick<WebWatchSceneRequest, 'characterId' | 'sceneId'>,
) {
	const res = await client.webWatchScene({ sessionId, ...opts });
	return res.participant;
}

/**
 * Creates a new scene owned by the given character and returns its SceneInfo.
 * The player_session_token rides the X-Session-Token cookie (set by the
 * gateway); only session_id/character_id/title/description are sent. Used by
 * the create-scene form — NOT the command path (structural write = typed RPC).
 */
export async function createScene(
	sessionId: string,
	opts: Pick<WebCreateSceneRequest, 'characterId' | 'title' | 'description'>,
) {
	const res = await client.webCreateScene({ sessionId, ...opts });
	return res.scene;
}

/**
 * Requests a scene export (JSONL or Markdown) for participants.
 * Returns content bytes, MIME type, and filename from the response.
 */
export async function exportScene(
	sessionId: string,
	opts: Pick<WebExportSceneRequest, 'characterId' | 'sceneId' | 'format'>,
) {
	return client.webExportScene({ sessionId, ...opts });
}

/**
 * Sets or clears the server-side scene focus for a connection.
 * Routing: the server delivers SCENE_ACTIVITY control frames only for
 * scenes that are NOT currently focused. Pass sceneId='' to clear focus.
 *
 * MUST NOT be called before connectionId is captured from STREAM_OPENED.
 */
export async function setSceneFocus(
	sessionId: string,
	connectionId: string,
	sceneId: string,
): Promise<void> {
	await client.webSetSceneFocus({ sessionId, connectionId, sceneId });
}

/**
 * Sends a raw command text on behalf of the given session.
 * Used by the composer to issue scene pose/say/ooc/<verb> commands.
 * Throws with the server's error_message when success===false so the
 * composer's catch block surfaces the failure instead of silently clearing
 * the draft (holomush-5rh.8.26 fix).
 */
export async function sendSceneCommand(
	sessionId: string,
	connectionId: string,
	cmd: string,
): Promise<void> {
	const res = await client.sendCommand({ sessionId, connectionId, text: cmd });
	if (!res.success) {
		throw new Error(res.errorMessage || 'Command failed');
	}
}

/**
 * Lists published (archived) scenes visible to any authenticated player.
 * Returns PublicSceneArchive summaries ordered newest-first.
 */
export async function listPublishedScenes(
	sessionId: string,
	opts: Partial<Pick<WebListPublishedScenesRequest, 'limit' | 'offset' | 'tags'>> = {},
) {
	const res = await client.webListPublishedScenes({
		sessionId,
		limit: opts.limit ?? 0,
		offset: opts.offset ?? 0,
		tags: opts.tags ?? [],
	});
	return res.archives;
}

/**
 * Fetches full public archive metadata for a published scene.
 * publishedSceneId is the publication-attempt ID (PublicSceneArchive.id).
 */
export async function getPublicSceneArchive(sessionId: string, publishedSceneId: string) {
	const res = await client.webGetPublicSceneArchive({ sessionId, publishedSceneId });
	return res;
}

/**
 * Ends a scene; returns the post-transition SceneInfo. Typed RPC (structural write).
 */
export async function endScene(
	sessionId: string,
	opts: Pick<WebEndSceneRequest, 'characterId' | 'sceneId'>,
) {
	const res = await client.webEndScene({ sessionId, ...opts });
	return res.scene;
}

/**
 * Pauses a scene; returns the post-transition SceneInfo. Typed RPC (structural write).
 */
export async function pauseScene(
	sessionId: string,
	opts: Pick<WebPauseSceneRequest, 'characterId' | 'sceneId'>,
) {
	const res = await client.webPauseScene({ sessionId, ...opts });
	return res.scene;
}

/**
 * Resumes a paused scene; returns the post-transition SceneInfo. Typed RPC (structural write).
 */
export async function resumeScene(
	sessionId: string,
	opts: Pick<WebResumeSceneRequest, 'characterId' | 'sceneId'>,
) {
	const res = await client.webResumeScene({ sessionId, ...opts });
	return res.scene;
}

/**
 * Toggles the character's per-scene notification mute. Structural write → typed
 * RPC, never the command path (gateway-boundary). Returns void — the response
 * is empty (SceneAccessService.MuteScene).
 */
export async function muteScene(
	sessionId: string,
	opts: Pick<WebMuteSceneRequest, 'characterId' | 'sceneId' | 'muted'>,
): Promise<void> {
	await client.webMuteScene({ sessionId, ...opts });
}

/**
 * Writes the character's global scene-notify preference (character-self scope,
 * no scene). Structural write → typed RPC. Returns void — the response is empty
 * (SceneAccessService.SetSceneNotifyPref).
 */
export async function setSceneNotifyPref(
	sessionId: string,
	opts: Pick<WebSetSceneNotifyPrefRequest, 'characterId' | 'enabled'>,
): Promise<void> {
	await client.webSetSceneNotifyPref({ sessionId, ...opts });
}

/** Applies a masked partial update to scene settings; returns the post-update SceneInfo. */
export async function updateScene(
	sessionId: string,
	opts: {
		characterId: string;
		sceneId: string;
		title?: string;
		description?: string;
		visibility?: string;
		poseOrderMode?: string;
		tags?: string[];
		contentWarnings?: string[];
		updateMask: { paths: string[] };
	},
) {
	const res = await client.webUpdateScene({ sessionId, ...opts });
	return res.scene;
}

/**
 * Invites target_character_id to scene sceneId on behalf of characterId.
 * Returns void — the response is empty (SceneAccessService.InviteToScene).
 */
export async function inviteToScene(
	sessionId: string,
	opts: Pick<WebInviteToSceneRequest, 'characterId' | 'sceneId' | 'targetCharacterId'>,
): Promise<void> {
	await client.webInviteToScene({ sessionId, ...opts });
}

/**
 * Kicks target_character_id from scene sceneId on behalf of characterId.
 * Returns void — the response is empty (SceneAccessService.KickFromScene).
 */
export async function kickFromScene(
	sessionId: string,
	opts: Pick<WebKickFromSceneRequest, 'characterId' | 'sceneId' | 'targetCharacterId'>,
): Promise<void> {
	await client.webKickFromScene({ sessionId, ...opts });
}

/**
 * Transfers scene ownership to new_owner_character_id on behalf of characterId.
 * Returns void — the response is empty (SceneAccessService.TransferOwnership).
 */
export async function transferOwnership(
	sessionId: string,
	opts: Pick<WebTransferOwnershipRequest, 'characterId' | 'sceneId' | 'newOwnerCharacterId'>,
): Promise<void> {
	await client.webTransferOwnership({ sessionId, ...opts });
}

/**
 * Leaves scene sceneId on behalf of characterId.
 * Returns void — the response is empty (SceneAccessService.LeaveScene).
 */
export async function leaveScene(
	sessionId: string,
	opts: Pick<WebLeaveSceneRequest, 'characterId' | 'sceneId'>,
): Promise<void> {
	await client.webLeaveScene({ sessionId, ...opts });
}

/**
 * Downloads a published scene archive as rendered content bytes.
 * format is 'jsonl' or 'markdown'. Returns content bytes, MIME type, and
 * (for markdown) the content. The response carries only content + mime_type;
 * callers supply the filename.
 */
export async function downloadPublicSceneArchive(
	sessionId: string,
	publishedSceneId: string,
	format: string,
) {
	return client.webDownloadPublicSceneArchive({ sessionId, publishedSceneId, format });
}

/**
 * Fetches a page of historical events for a scene IC stream.
 * notAfterMs should be set to attachMomentMs from REPLAY_COMPLETE to
 * avoid the connect-time replay/backfill race (holomush-iu8j).
 */
export async function queryStreamHistory(
	sessionId: string,
	stream: string,
	opts: { count?: number; notAfterMs?: bigint; notBeforeMs?: bigint } = {},
) {
	const res = await client.webQueryStreamHistory({
		sessionId,
		stream,
		count: opts.count ?? 0,
		notAfterMs: opts.notAfterMs ?? 0n,
		notBeforeMs: opts.notBeforeMs ?? 0n,
		cursor: new Uint8Array(),
	});
	return res;
}

/**
 * Starts a publish vote on the given scene (structural write → typed RPC, not
 * the command path). Returns the new attempt id + number.
 */
export async function startScenePublish(
	sessionId: string,
	opts: Pick<WebStartScenePublishRequest, 'characterId' | 'sceneId'>,
) {
	return client.webStartScenePublish({ sessionId, ...opts });
}

/** Casts or changes the character's vote (true = yes) on an in-flight attempt. */
export async function castPublishSceneVote(
	sessionId: string,
	opts: Pick<WebCastPublishSceneVoteRequest, 'characterId' | 'publishedSceneId' | 'vote'>,
) {
	return client.webCastPublishSceneVote({ sessionId, ...opts });
}

/** Withdraws (cancels) an in-flight publish attempt the character owns. */
export async function withdrawScenePublish(
	sessionId: string,
	opts: Pick<WebWithdrawScenePublishRequest, 'characterId' | 'publishedSceneId'>,
) {
	return client.webWithdrawScenePublish({ sessionId, ...opts });
}

/**
 * Reads the participant-gated published-scene snapshot (status + aggregate
 * yes/no/pending tally). Throws ConnectError(PermissionDenied) for
 * non-participants — callers MUST treat that as observer mode, not an error.
 * Optional signal allows callers to abort the request (e.g., debounced tally
 * refetch superseded by a newer in-flight call).
 */
export async function getPublishedScene(
	sessionId: string,
	opts: Pick<WebGetPublishedSceneRequest, 'characterId' | 'publishedSceneId'>,
	signal?: AbortSignal,
) {
	return client.webGetPublishedScene({ sessionId, ...opts }, { signal });
}
