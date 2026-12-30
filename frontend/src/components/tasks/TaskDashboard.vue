<template>
	<section
		v-if="!loading && dashboard"
		class="jj-dashboard"
	>
		<div class="kpi-grid">
			<div class="kpi-card is-pending">
				<span class="kpi-label">Pending</span>
				<strong class="kpi-value">{{ dashboard.pending_count }}</strong>
			</div>
			<div class="kpi-card is-progress">
				<span class="kpi-label">In Progress</span>
				<strong class="kpi-value">{{ dashboard.in_progress_count }}</strong>
			</div>
			<div class="kpi-card is-hold">
				<span class="kpi-label">On Hold</span>
				<strong class="kpi-value">{{ dashboard.on_hold_count }}</strong>
			</div>
			<div class="kpi-card is-approval">
				<span class="kpi-label">Pending Approval</span>
				<strong class="kpi-value">{{ dashboard.pending_approval_count }}</strong>
			</div>
			<div class="kpi-card is-done">
				<span class="kpi-label">Completed <span aria-hidden="true">😊</span></span>
				<strong class="kpi-value">{{ dashboard.completed_count }}</strong>
			</div>
		</div>

		<div
			v-if="(dashboard.approvals_waiting?.length ?? 0) > 0 && authStore.isManagerOrAdmin"
			class="dashboard-panel approvals-panel"
		>
			<div class="panel-header">
				<h2 class="panel-title">
					Waiting Your Approval ({{ dashboard.approvals_waiting?.length ?? 0 }})
				</h2>
			</div>
			<ul class="action-list">
				<li
					v-for="item in dashboard.approvals_waiting"
					:key="`ap-${item.id}`"
					class="action-row"
				>
					<RouterLink
						:to="{name: 'task.detail', params: {id: item.id}}"
						class="action-link"
					>
						<span class="action-title">{{ item.title }}</span>
						<span class="action-meta">
							{{ (item.assignees ?? []).map(a => a.name || a.username).join(', ') || 'Unassigned' }}
						</span>
					</RouterLink>
					<div class="approval-buttons">
						<button
							type="button"
							class="btn-approve"
							:disabled="busyId === item.id"
							@click="decideApproval(item.id, 'approve')"
						>
							Approve
						</button>
						<button
							type="button"
							class="btn-sendback"
							:disabled="busyId === item.id"
							@click="decideApproval(item.id, 'send_back')"
						>
							Send Back
						</button>
					</div>
				</li>
			</ul>
		</div>

		<div
			v-if="latestComments.length > 0"
			class="dashboard-panel"
		>
			<div class="panel-header">
				<h2 class="panel-title">
					💬 Latest Comments
				</h2>
			</div>
			<ul class="action-list">
				<li
					v-for="c in latestComments"
					:key="`lc-${c.id}`"
					class="action-row"
				>
					<RouterLink
						:to="{name: 'task.detail', params: {id: c.task_id}}"
						class="comment-row-link"
					>
						<div class="comment-row-top">
							<strong class="comment-author">{{ c.author_name }}</strong>
							<span class="comment-project">{{ c.project_name }}</span>
							<span class="comment-task">{{ c.task_title }}</span>
							<span
								v-if="c.created"
								class="comment-time"
							>{{ formatCommentTime(c.created) }}</span>
						</div>
						<p class="comment-preview">
							{{ c.comment || '(Empty comment)' }}
						</p>
					</RouterLink>
				</li>
			</ul>
		</div>
		<TaskTrackerTable
			v-if="dashboard.tasks && dashboard.tasks.length > 0"
			:tasks="dashboard.tasks"
		/>
	</section>
</template>

<script setup lang="ts">
import {onMounted, ref, watch} from 'vue'
import {useAuthStore} from '@/stores/auth'
import TaskTrackerTable, {type TrackerTask} from '@/components/tasks/TaskTrackerTable.vue'
import {getToken} from '@/helpers/auth'
import {success} from '@/message'

type Assignee = {id: number, username: string, name: string, role: string}
type TaskSummary = {
	id: number,
	title: string,
	workflow_status: string,
	due_date?: string,
	is_overdue: boolean,
	priority: number,
	assignees: Assignee[],
}
type DashboardData = {
	role: string,
	pending_count: number,
	in_progress_count: number,
	on_hold_count: number,
	pending_approval_count: number,
	completed_count: number,
	overdue_count: number,
	due_first_tasks: TaskSummary[],
	approvals_waiting: TaskSummary[],
	tasks: TrackerTask[],
}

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

const props = defineProps<{
	refreshKey?: number,
}>()

const emit = defineEmits<{
	updated: [],
}>()

const authStore = useAuthStore()
const dashboard = ref<DashboardData | null>(null)
const latestComments = ref<LatestComment[]>([])
const loading = ref(true)
const busyId = ref<number | null>(null)

function apiUrl(path: string) {
	const base = (window.API_URL || '').replace(/\/+$/, '')
	return `${base}${path}`
}

function formatCommentTime(iso: string) {
	const d = new Date(iso)
	if (Number.isNaN(d.getTime())) return ''
	return d.toLocaleString(undefined, {day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit'})
}

async function fetchLatestComments() {
	try {
		const res = await fetch(apiUrl('/api/v2/comments/latest'), {
			headers: {Authorization: `Bearer ${getToken()}`},
		})
		if (!res.ok) return
		const data = await res.json()
		latestComments.value = Array.isArray(data?.comments) ? data.comments : []
	} catch {
		// keep dashboard usable even if comments request fails
	}
}

async function fetchDashboard() {
	try {
		const res = await fetch(apiUrl('/api/v2/dashboard'), {
			headers: {Authorization: `Bearer ${getToken()}`},
		})
		if (!res.ok) return
		dashboard.value = await res.json()
	} finally {
		loading.value = false
	}
	fetchLatestComments()
}

async function decideApproval(taskId: number, action: 'approve' | 'send_back') {
	busyId.value = taskId
	try {
		const res = await fetch(apiUrl(`/api/v2/tasks/${taskId}/approval`), {
			method: 'POST',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({action}),
		})
		if (!res.ok) return
		success({message: action === 'approve' ? 'Task approved as Completed.' : 'Task sent back to In Progress.'})
		await fetchDashboard()
		emit('updated')
	} finally {
		busyId.value = null
	}
}

watch(() => props.refreshKey, () => {
	fetchDashboard()
})

onMounted(fetchDashboard)
</script>

<style scoped lang="scss">
.jj-dashboard {
	max-inline-size: $desktop;
	inline-size: 100%;
	margin: 1.25rem auto 0.5rem;
	text-align: start;
	display: flex;
	flex-direction: column;
	gap: 0.9rem;
}

.kpi-grid {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
	gap: 0.65rem;
}

.kpi-card {
	background: var(--white, #FFFFFF);
	border: 1px solid var(--border, #E2E8F0);
	border-radius: 10px;
	padding: 0.7rem 0.9rem;
	display: flex;
	flex-direction: column;
	gap: 0.15rem;
	border-block-start: 3px solid var(--grey-300);

	&.is-pending { border-block-start-color: #64748b; }
	&.is-progress { border-block-start-color: #087E75; }
	&.is-hold { border-block-start-color: #d97706; }
	&.is-approval { border-block-start-color: #7c3aed; }
	&.is-done { border-block-start-color: #059669; }
}

.kpi-label {
	font-size: 0.76rem;
	font-weight: 600;
	color: var(--grey-500, #64748b);
}

.kpi-value {
	font-size: 1.45rem;
	line-height: 1.15;
	color: var(--text, #1E293B);
}

.dashboard-panel {
	background: var(--white, #FFFFFF);
	border: 1px solid var(--border, #E2E8F0);
	border-radius: 10px;
	padding: 0.8rem 1rem;

	&.approvals-panel {
		border-color: #c4b5fd;
		background: #faf5ff;
	}
}

.panel-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 0.5rem;
	margin-block-end: 0.55rem;
}

.panel-title {
	font-size: 0.95rem;
	font-weight: 700;
	margin: 0;
	color: var(--text, #1E293B);
}

.overdue-pill {
	font-size: 0.72rem;
	font-weight: 700;
	padding: 0.15rem 0.55rem;
	border-radius: 999px;
	background: #fee2e2;
	color: #b91c1c;
}

.action-list {
	list-style: none;
	margin: 0;
	padding: 0;
	display: flex;
	flex-direction: column;
	gap: 0.35rem;
}

.action-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 0.75rem;
	padding: 0.45rem 0.55rem;
	border-radius: 8px;
	transition: background-color 0.15s ease;

	&:hover {
		background: rgba(15, 23, 42, 0.04);
	}
}

.action-link {
	display: flex;
	align-items: center;
	gap: 0.6rem;
	flex: 1 1 auto;
	min-inline-size: 0;
	color: inherit;
	text-decoration: none;
}

.action-title {
	font-weight: 600;
	font-size: 0.9rem;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.action-meta {
	margin-inline-start: auto;
	font-size: 0.78rem;
	color: var(--grey-500, #64748b);
	flex-shrink: 0;
}

.action-due {
	margin-inline-start: auto;
	font-size: 0.78rem;
	font-weight: 600;
	color: var(--grey-500, #64748b);
	flex-shrink: 0;
	display: inline-flex;
	align-items: center;
	gap: 0.3rem;

	&.is-overdue {
		color: #dc2626;
	}

	&.is-due-soon {
		color: #d97706;
	}
}

.due-emoji {
	font-size: 1rem;
	line-height: 1;
}

.status-pill {
	font-size: 0.7rem;
	font-weight: 700;
	padding: 0.14rem 0.5rem;
	border-radius: 999px;
	white-space: nowrap;
	flex-shrink: 0;

	&.status-pending { background: #f1f5f9; color: #475569; }
	&.status-in_progress { background: #dbeafe; color: #1d4ed8; }
	&.status-on_hold { background: #fef3c7; color: #b45309; }
	&.status-pending_approval { background: #ede9fe; color: #6d28d9; }
	&.status-completed { background: #d1fae5; color: #047857; }
}

.approval-buttons {
	display: flex;
	gap: 0.4rem;
	flex-shrink: 0;
}

.btn-approve,
.btn-sendback {
	border: none;
	border-radius: 6px;
	padding: 0.28rem 0.65rem;
	font-size: 0.76rem;
	font-weight: 600;
	cursor: pointer;

	&:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}
}

.btn-approve {
	background: #059669;
	color: #ffffff;
}

.btn-sendback {
	background: #e2e8f0;
	color: #334155;
}

.comment-row-link {
	display: flex;
	flex-direction: column;
	gap: 0.2rem;
	inline-size: 100%;
	min-inline-size: 0;
	color: inherit;
	text-decoration: none;
}

.comment-row-top {
	display: flex;
	align-items: center;
	gap: 0.45rem;
	flex-wrap: wrap;
	font-size: 0.8rem;
}

.comment-author {
	color: #1E293B;
}

.comment-project {
	background: #F0FDFA;
	color: #087E75;
	border: 1px solid #CCFBF1;
	font-size: 0.7rem;
	font-weight: 600;
	padding: 0.05rem 0.45rem;
	border-radius: 999px;
}

.comment-task {
	color: #475569;
	font-weight: 600;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	max-inline-size: 320px;
}

.comment-time {
	margin-inline-start: auto;
	font-size: 0.74rem;
	color: #64748B;
	flex-shrink: 0;
}

.comment-preview {
	margin: 0;
	font-size: 0.84rem;
	color: #334155;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}
</style>
