<template>
	<Transition name="popup-slide">
		<div
			v-if="activeComment"
			class="comment-popup"
			role="alert"
			aria-live="polite"
		>
			<div class="popup-top">
				<span class="popup-badge">💬 Latest Comment</span>
				<button
					type="button"
					class="popup-close"
					aria-label="Close comment popup"
					@click.stop="dismissPopup"
				>
					✕
				</button>
			</div>

			<button
				type="button"
				class="popup-body"
				@click="openTask(activeComment.task_id)"
			>
				<div class="popup-meta">
					<strong>{{ activeComment.author_name }}</strong>
					<span class="popup-dot">·</span>
					<span class="popup-project">{{ activeComment.project_name }}</span>
					<span
						v-if="activeComment.created"
						class="popup-time"
					>
						{{ formatTime(activeComment.created) }}
					</span>
				</div>
				<div class="popup-task">
					{{ activeComment.task_title }}
				</div>
				<p class="popup-text">
					{{ activeComment.comment || '(Empty comment)' }}
				</p>
				<span class="popup-cta">Click to open task →</span>
			</button>
		</div>
	</Transition>
</template>

<script setup lang="ts">
import {onBeforeUnmount, onMounted, ref} from 'vue'
import {useRouter} from 'vue-router'
import {useAuthStore} from '@/stores/auth'
import {getToken} from '@/helpers/auth'

type LatestComment = {
	id: number,
	task_id: number,
	task_title: string,
	project_name: string,
	author_id: number,
	author_name: string,
	comment: string,
	created: string,
}

const router = useRouter()
const authStore = useAuthStore()
const activeComment = ref<LatestComment | null>(null)
let timer: ReturnType<typeof setInterval> | null = null

function storageKey() {
	const uid = authStore.user?.id ?? 'anon'
	return `jj-last-seen-comment-${uid}`
}

function getLastSeenId(): number {
	try {
		const raw = localStorage.getItem(storageKey())
		const parsed = raw ? Number.parseInt(raw, 10) : 0
		return Number.isFinite(parsed) ? parsed : 0
	} catch {
		return 0
	}
}

function setLastSeenId(id: number) {
	try {
		localStorage.setItem(storageKey(), String(id))
	} catch {
		// ignore storage errors
	}
}

function apiUrl(path: string) {
	const base = (window.API_URL || '').replace(/\/+$/, '')
	return `${base}${path}`
}

function formatTime(iso: string) {
	const d = new Date(iso)
	if (Number.isNaN(d.getTime())) return ''
	return d.toLocaleTimeString(undefined, {hour: '2-digit', minute: '2-digit'})
}

async function pollLatestComment() {
	const token = getToken()
	if (!token) return
	try {
		const res = await fetch(apiUrl('/api/v2/comments/latest'), {
			headers: {Authorization: `Bearer ${token}`},
		})
		if (!res.ok) return
		const data = await res.json()
		const list: LatestComment[] = Array.isArray(data?.comments) ? data.comments : []
		if (list.length === 0) return

		const newest = list[0]
		const lastSeen = getLastSeenId()
		if (newest.id > lastSeen) {
			activeComment.value = newest
		}
	} catch {
		// ignore transient network glitches during polling
	}
}

function dismissPopup() {
	if (activeComment.value) {
		setLastSeenId(activeComment.value.id)
		activeComment.value = null
	}
}

function openTask(taskId: number) {
	dismissPopup()
	router.push({name: 'task.detail', params: {id: taskId}})
}

onMounted(() => {
	pollLatestComment()
	timer = setInterval(pollLatestComment, 8000)
})

onBeforeUnmount(() => {
	if (timer) {
		clearInterval(timer)
		timer = null
	}
})
</script>

<style scoped lang="scss">
.comment-popup {
	position: fixed;
	inset-block-end: 1.25rem;
	inset-inline-end: 1.25rem;
	inline-size: min(360px, calc(100vw - 2rem));
	background: #FFFFFF;
	border: 1px solid #E2E8F0;
	border-inline-start: 4px solid #087E75;
	border-radius: 12px;
	box-shadow: 0 12px 32px rgba(15, 23, 42, 0.16);
	z-index: 4800;
	overflow: hidden;
}

.popup-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: 0.5rem 0.75rem 0.35rem;
	background: #F0FDFA;
	border-block-end: 1px solid #E2E8F0;
}

.popup-badge {
	font-size: 0.74rem;
	font-weight: 700;
	color: #087E75;
}

.popup-close {
	border: none;
	background: transparent;
	color: #64748B;
	font-size: 0.9rem;
	font-weight: 700;
	cursor: pointer;
	padding: 0.1rem 0.35rem;
	border-radius: 6px;

	&:hover {
		background: #E2E8F0;
		color: #1E293B;
	}
}

.popup-body {
	display: flex;
	flex-direction: column;
	align-items: flex-start;
	gap: 0.28rem;
	inline-size: 100%;
	padding: 0.7rem 0.85rem 0.8rem;
	background: transparent;
	border: none;
	text-align: start;
	cursor: pointer;
	color: #1E293B;

	&:hover {
		background: #F8FAFC;
	}
}

.popup-meta {
	display: flex;
	align-items: center;
	gap: 0.3rem;
	inline-size: 100%;
	font-size: 0.78rem;
	color: #475569;
}

.popup-dot {
	color: #94A3B8;
}

.popup-project {
	background: #F1F5F9;
	color: #087E75;
	font-weight: 600;
	padding: 0.08rem 0.45rem;
	border-radius: 999px;
	font-size: 0.7rem;
}

.popup-time {
	margin-inline-start: auto;
	font-size: 0.72rem;
	color: #64748B;
}

.popup-task {
	font-size: 0.86rem;
	font-weight: 700;
	color: #1E293B;
}

.popup-text {
	margin: 0;
	font-size: 0.84rem;
	line-height: 1.4;
	color: #334155;
	display: -webkit-box;
	-webkit-line-clamp: 3;
	-webkit-box-orient: vertical;
	overflow: hidden;
}

.popup-cta {
	margin-block-start: 0.2rem;
	font-size: 0.74rem;
	font-weight: 700;
	color: #087E75;
}

.popup-slide-enter-active,
.popup-slide-leave-active {
	transition: opacity 0.22s ease, transform 0.22s ease;
}

.popup-slide-enter-from,
.popup-slide-leave-to {
	opacity: 0;
	transform: translateY(14px);
}
</style>
