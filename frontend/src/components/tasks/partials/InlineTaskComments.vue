<template>
	<div
		class="inline-comments"
		@click.stop
		@keyup.stop
	>
		<div
			v-if="isLoading"
			class="inline-comments-state"
		>
			Loading comments…
		</div>
		<div
			v-else-if="isError"
			class="inline-comments-state is-error"
		>
			Could not load comments.
		</div>
		<template v-else>
			<ul
				v-if="comments.length > 0"
				class="inline-comments-list"
			>
				<li
					v-for="item in comments"
					:key="item.id"
					class="inline-comment-item"
				>
					<span class="comment-avatar">
						{{ initialFor(item.author) }}
					</span>
					<div class="comment-body">
						<div class="comment-meta">
							<span class="comment-author">{{ authorName(item.author) }}</span>
							<RoleBadge
								v-if="item.author?.role === 'manager'"
								:role="item.author.role"
							/>
							<span
								v-if="item.created"
								class="comment-time"
							>{{ formatDateSince(item.created) }}</span>
						</div>
						<!-- eslint-disable-next-line vue/no-v-html -->
						<div
							class="comment-text"
							v-html="renderSafe(item.comment)"
						/>
					</div>
				</li>
			</ul>
			<div
				v-else
				class="inline-comments-state"
			>
				No comments yet.
			</div>

			<form
				class="inline-comment-form"
				@submit.prevent="submitReply"
			>
				<input
					v-model="replyText"
					type="text"
					class="inline-comment-input"
					placeholder="Write a reply…"
					:disabled="isSending"
				>
				<button
					type="submit"
					class="inline-comment-send"
					:disabled="isSending || !replyText.trim()"
				>
					{{ isSending ? 'Sending…' : 'Send' }}
				</button>
			</form>
		</template>
	</div>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import DOMPurify from 'dompurify'

import RoleBadge from '@/components/misc/RoleBadge.vue'
import {commentsQuery, useCreateCommentMutation} from '@/client/queries/comments'
import {formatDateSince} from '@/helpers/time/formatDate'
import {getDisplayName} from '@/helpers/user'
import type {User as IUser} from '@/client/generated'

const props = defineProps<{
	taskId: number,
}>()

const {data, isLoading, isError} = useQuery(computed(() => commentsQuery(props.taskId, 'asc', 1)))
const comments = computed(() => data.value?.items ?? [])

const createCommentMutation = useCreateCommentMutation()
const replyText = ref('')
const isSending = ref(false)

function authorName(author?: IUser) {
	return getDisplayName(author) || 'Unknown'
}

function initialFor(author?: IUser) {
	return authorName(author).slice(0, 1).toUpperCase()
}

function renderSafe(raw: string) {
	return DOMPurify.sanitize(raw ?? '')
}

async function submitReply() {
	const trimmed = replyText.value.trim()
	if (!trimmed || isSending.value) return
	isSending.value = true
	try {
		await createCommentMutation.mutateAsync({
			taskId: props.taskId,
			comment: `<p>${escapeHtml(trimmed)}</p>`,
		})
		replyText.value = ''
	} finally {
		isSending.value = false
	}
}

function escapeHtml(text: string) {
	return text
		.replace(/&/g, '&amp;')
		.replace(/</g, '&lt;')
		.replace(/>/g, '&gt;')
		.replace(/"/g, '&quot;')
		.replace(/'/g, '&#39;')
}
</script>

<style scoped lang="scss">
.inline-comments {
	margin: 0.15rem 0.75rem 0.6rem 2.5rem;
	padding: 0.7rem 0.85rem;
	background: var(--grey-100, #f8fafc);
	border: 1px solid var(--grey-200, #e2e8f0);
	border-radius: 10px;
	text-align: start;
}

.inline-comments-state {
	font-size: 0.82rem;
	color: var(--grey-500, #64748b);
	padding-block: 0.25rem;

	&.is-error {
		color: var(--danger, #dc2626);
	}
}

.inline-comments-list {
	list-style: none;
	margin: 0;
	padding: 0;
	display: flex;
	flex-direction: column;
	gap: 0.6rem;
}

.inline-comment-item {
	display: flex;
	align-items: flex-start;
	gap: 0.6rem;
}

.comment-avatar {
	inline-size: 26px;
	block-size: 26px;
	border-radius: 100%;
	background: #e0f2fe;
	color: #0369a1;
	font-size: 0.72rem;
	font-weight: 700;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	margin-block-start: 0.1rem;
}

.comment-body {
	min-inline-size: 0;
	flex: 1 1 auto;
}

.comment-meta {
	display: flex;
	align-items: center;
	gap: 0.45rem;
	flex-wrap: wrap;
	margin-block-end: 0.15rem;
}

.comment-author {
	font-size: 0.82rem;
	font-weight: 600;
	color: var(--grey-700, #334155);
}

.comment-time {
	font-size: 0.74rem;
	color: var(--grey-400, #94a3b8);
}

.comment-text {
	font-size: 0.86rem;
	line-height: 1.45;
	color: var(--text, #1e293b);
	overflow-wrap: anywhere;

	:deep(p) {
		margin: 0;
	}
}

.inline-comment-form {
	display: flex;
	align-items: center;
	gap: 0.5rem;
	margin-block-start: 0.65rem;
	padding-block-start: 0.55rem;
	border-block-start: 1px solid var(--grey-200, #e2e8f0);
}

.inline-comment-input {
	flex: 1 1 auto;
	min-inline-size: 0;
	padding: 0.38rem 0.65rem;
	border-radius: 7px;
	border: 1px solid var(--grey-300, #cbd5e1);
	background: var(--white, #ffffff);
	font-size: 0.84rem;
	color: var(--text, #1e293b);

	&:focus {
		outline: none;
		border-color: var(--primary, #087E75);
		box-shadow: 0 0 0 2px rgba(8, 126, 117, 0.18);
	}
}

.inline-comment-send {
	padding: 0.38rem 0.85rem;
	border-radius: 7px;
	border: none;
	background: var(--primary, #087E75);
	color: #ffffff;
	font-size: 0.82rem;
	font-weight: 600;
	cursor: pointer;
	flex-shrink: 0;

	&:hover:not(:disabled) {
		filter: brightness(0.95);
	}

	&:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}
}
</style>
