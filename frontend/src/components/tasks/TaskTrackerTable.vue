<template>
	<div class="tracker-wrapper">
		<div class="tracker-header">
			<div>
				<h2 class="tracker-title">
					{{ headingText }}
				</h2>
				<p class="tracker-count">
					Showing {{ visibleRows.length }} of {{ filteredTasks.length }} matching tasks
					<span v-if="filteredTasks.length !== tasks.length">({{ tasks.length }} total)</span>
				</p>
			</div>
			<button
				v-if="hasActiveFilters"
				type="button"
				class="btn-clear"
				@click="clearFilters"
			>
				Clear Filters
			</button>
		</div>

		<div class="filter-bar">
			<input
				v-model="searchQuery"
				type="text"
				class="filter-input"
				placeholder="Search project, task, owner, or comment…"
			>
			<select
				v-model="projectFilter"
				class="filter-select"
				aria-label="Filter by Project"
			>
				<option value="">
					All Projects
				</option>
				<option
					v-for="proj in projectOptions"
					:key="proj"
					:value="proj"
				>
					{{ proj }}
				</option>
			</select>
			<select
				v-model="ownerFilter"
				class="filter-select"
				aria-label="Filter by Owner"
			>
				<option value="">
					All Owners
				</option>
				<option
					v-for="owner in ownerOptions"
					:key="owner"
					:value="owner"
				>
					{{ owner }}
				</option>
			</select>
			<select
				v-model="statusFilter"
				class="filter-select"
				aria-label="Filter by Status"
			>
				<option value="all">
					All Statuses
				</option>
				<option value="open">
					Open / Pending
				</option>
				<option value="pending">
					Pending
				</option>
				<option value="in_progress">
					In Progress
				</option>
				<option value="on_hold">
					On Hold
				</option>
				<option value="pending_approval">
					Pending Approval
				</option>
				<option value="completed">
					Completed
				</option>
			</select>
			<select
				v-model="priorityFilter"
				class="filter-select"
				aria-label="Filter by Priority"
			>
				<option value="all">
					All Priorities
				</option>
				<option value="high">
					High / Urgent
				</option>
				<option value="medium">
					Medium
				</option>
				<option value="low">
					Low
				</option>
				<option value="unset">
					Unset
				</option>
			</select>
		</div>

		<div class="table-scroll">
			<table class="tracker-table">
				<thead>
					<tr>
						<th class="col-sl">
							SL#
						</th>
						<th class="col-project">
							Project
						</th>
						<th class="col-task">
							Task
						</th>
						<th class="col-owner">
							Owner
						</th>
						<th class="col-status">
							Status
						</th>
						<th class="col-priority">
							Priority
						</th>
						<th class="col-target-date">
							Target Date
						</th>
						<th class="col-comment">
							Latest Comment
						</th>
					</tr>
				</thead>
				<tbody>
					<tr v-if="visibleRows.length === 0">
						<td
							colspan="8"
							class="empty-cell"
						>
							No tasks match your current filters.
						</td>
					</tr>
					<tr
						v-for="(task, idx) in visibleRows"
						:key="task.id"
					>
						<td class="col-sl">
							{{ pageStart + idx + 1 }}
						</td>
						<td class="col-project">
							{{ task.project_name || 'Inbox' }}
						</td>
						<td class="col-task">
							<RouterLink
								:to="{name: 'task.detail', params: {id: task.id}}"
								class="task-link"
							>
								{{ task.title }}
							</RouterLink>
						</td>
						<td class="col-owner">
							{{ ownerLabel(task) }}
						</td>
						<td class="col-status">
							<span
								class="status-pill"
								:class="`status-${task.workflow_status}`"
							>{{ statusLabel(task.workflow_status) }}<span
								v-if="task.workflow_status === 'completed'"
								aria-hidden="true"
							> 😊</span></span>
						</td>
						<td class="col-priority">
							<span
								class="priority-pill"
								:class="`priority-${priorityBucket(task.priority)}`"
							>{{ priorityLabel(task.priority) }}</span>
						</td>
						<td
							class="col-target-date"
							:class="targetDateClass(task)"
						>
							{{ formatTargetDate(task) }}
						</td>
						<td class="col-comment">
							<template v-if="task.latest_comment">
								<strong
									v-if="task.latest_comment_by"
									class="comment-by"
								>{{ task.latest_comment_by }}: </strong>
								<span>{{ task.latest_comment }}</span>
							</template>
							<span
								v-else-if="task.remark"
								class="remark-fallback"
							>{{ task.remark }}</span>
							<span
								v-else
								class="muted-dash"
							>—</span>
						</td>
					</tr>
				</tbody>
			</table>
		</div>

		<div
			v-if="filteredTasks.length > pageSize && !showAll"
			class="pagination-bar"
		>
			<button
				type="button"
				class="page-btn"
				:disabled="currentPage <= 1"
				@click="currentPage--"
			>
				Prev
			</button>
			<span class="page-info">
				Page {{ currentPage }} of {{ totalPages }}
			</span>
			<button
				type="button"
				class="page-btn"
				:disabled="currentPage >= totalPages"
				@click="currentPage++"
			>
				Next
			</button>
			<button
				type="button"
				class="page-btn is-link"
				@click="showAll = true"
			>
				Show all ({{ filteredTasks.length }})
			</button>
		</div>
		<div
			v-else-if="showAll && filteredTasks.length > pageSize"
			class="pagination-bar"
		>
			<button
				type="button"
				class="page-btn is-link"
				@click="showAll = false; currentPage = 1"
			>
				Show 25 per page
			</button>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useAuthStore} from '@/stores/auth'

type Assignee = {id: number, username: string, name: string, role: string}
export type TrackerTask = {
	id: number,
	project_id: number,
	project_name?: string,
	title: string,
	workflow_status: string,
	remark?: string,
	latest_comment?: string,
	latest_comment_by?: string,
	done: boolean,
	priority: number,
	due_date?: string,
	is_overdue: boolean,
	created_by_id: number,
	created_by_name?: string,
	assignees: Assignee[],
}

const props = defineProps<{
	tasks: TrackerTask[],
}>()

const authStore = useAuthStore()

// Default: Owner/Admin sees ALL tasks (ready to filter); Managers & Employees start on Open/Pending.
const searchQuery = ref('')
const projectFilter = ref('')
const ownerFilter = ref('')
const statusFilter = ref(authStore.isOwnerAdmin ? 'all' : 'open')
const priorityFilter = ref('all')

const pageSize = 25
const currentPage = ref(1)
const showAll = ref(false)

const headingText = computed(() => {
	if (authStore.isOwnerAdmin) return 'All Tasks Tracker'
	if (authStore.isManager) return 'Pending & Team Tasks Tracker'
	return 'My Pending Tasks Tracker'
})

function ownerNames(task: TrackerTask): string[] {
	const list = task.assignees ?? []
	if (list.length > 0) {
		return list.map(a => a.name || a.username)
	}
	return task.created_by_name ? [task.created_by_name] : []
}

function ownerLabel(task: TrackerTask): string {
	return ownerNames(task).join(', ') || 'Unassigned'
}

function priorityBucket(priority: number) {
	if (priority >= 3) return 'high'
	if (priority === 2) return 'medium'
	if (priority === 1) return 'low'
	return 'unset'
}

function priorityLabel(priority: number) {
	if (priority >= 4) return 'Urgent'
	if (priority === 3) return 'High'
	if (priority === 2) return 'Medium'
	if (priority === 1) return 'Low'
	return '—'
}

function statusLabel(status: string) {
	switch (status) {
	case 'in_progress': return 'In Progress'
	case 'on_hold': return 'On Hold'
	case 'pending_approval': return 'Pending Approval'
	case 'completed': return 'Completed'
	default: return 'Pending'
	}
}

const THREE_DAYS_MS = 3 * 24 * 60 * 60 * 1000

function formatTargetDate(task: TrackerTask) {
	if (!task.due_date) return '—'
	const d = new Date(task.due_date)
	if (Number.isNaN(d.getTime())) return '—'
	return d.toLocaleDateString(undefined, {day: 'numeric', month: 'short', year: 'numeric'})
}

function targetDateClass(task: TrackerTask) {
	if (!task.due_date || task.workflow_status === 'completed') return ''
	if (task.is_overdue) return 'is-overdue-date'
	const diff = new Date(task.due_date).getTime() - Date.now()
	if (!Number.isNaN(diff) && diff >= 0 && diff <= THREE_DAYS_MS) return 'is-soon-date'
	return ''
}

const projectOptions = computed(() => {
	const set = new Set<string>()
	for (const t of props.tasks) {
		set.add(t.project_name || 'Inbox')
	}
	return Array.from(set).sort((a, b) => a.localeCompare(b))
})

const ownerOptions = computed(() => {
	const set = new Set<string>()
	for (const t of props.tasks) {
		for (const name of ownerNames(t)) {
			set.add(name)
		}
	}
	return Array.from(set).sort((a, b) => a.localeCompare(b))
})

const filteredTasks = computed(() => {
	const q = searchQuery.value.trim().toLowerCase()
	return props.tasks.filter((task) => {
		const proj = task.project_name || 'Inbox'
		if (projectFilter.value && proj !== projectFilter.value) return false
		if (ownerFilter.value && !ownerNames(task).includes(ownerFilter.value)) return false
		if (statusFilter.value === 'open' && task.workflow_status === 'completed') return false
		if (statusFilter.value !== 'all' && statusFilter.value !== 'open' && task.workflow_status !== statusFilter.value) return false
		if (priorityFilter.value !== 'all' && priorityBucket(task.priority) !== priorityFilter.value) return false
		if (q) {
			const hay = `${proj} ${task.title} ${ownerLabel(task)} ${task.latest_comment ?? ''} ${task.latest_comment_by ?? ''} ${task.remark ?? ''}`.toLowerCase()
			if (!hay.includes(q)) return false
		}
		return true
	})
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredTasks.value.length / pageSize)))
const pageStart = computed(() => showAll.value ? 0 : (currentPage.value - 1) * pageSize)
const visibleRows = computed(() => showAll.value
	? filteredTasks.value
	: filteredTasks.value.slice(pageStart.value, pageStart.value + pageSize))

const hasActiveFilters = computed(() =>
	searchQuery.value !== ''
	|| projectFilter.value !== ''
	|| ownerFilter.value !== ''
	|| statusFilter.value !== (authStore.isOwnerAdmin ? 'all' : 'open')
	|| priorityFilter.value !== 'all',
)

function clearFilters() {
	searchQuery.value = ''
	projectFilter.value = ''
	ownerFilter.value = ''
	statusFilter.value = authStore.isOwnerAdmin ? 'all' : 'open'
	priorityFilter.value = 'all'
	currentPage.value = 1
}

watch([searchQuery, projectFilter, ownerFilter, statusFilter, priorityFilter], () => {
	currentPage.value = 1
})
</script>

<style scoped lang="scss">
.tracker-wrapper {
	background: var(--white, #FFFFFF);
	border: 1px solid var(--border, #E2E8F0);
	border-radius: 10px;
	padding: 0.9rem 1rem;
	display: flex;
	flex-direction: column;
	gap: 0.7rem;
}

.tracker-header {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: 0.75rem;
	flex-wrap: wrap;
}

.tracker-title {
	font-size: 1.02rem;
	font-weight: 700;
	margin: 0;
	color: var(--text, #1E293B);
}

.tracker-count {
	font-size: 0.78rem;
	color: var(--grey-500, #64748b);
	margin: 0.15rem 0 0;
}

.btn-clear {
	border: 1px solid var(--grey-300, #cbd5e1);
	background: var(--white, #fff);
	color: var(--grey-700, #334155);
	border-radius: 6px;
	padding: 0.28rem 0.65rem;
	font-size: 0.78rem;
	font-weight: 600;
	cursor: pointer;

	&:hover {
		background: var(--grey-100, #f1f5f9);
	}
}

.filter-bar {
	display: flex;
	flex-wrap: wrap;
	gap: 0.5rem;
}

.filter-input {
	flex: 1 1 220px;
	min-inline-size: 180px;
	padding: 0.36rem 0.65rem;
	border-radius: 6px;
	border: 1px solid var(--grey-300, #cbd5e1);
	font-size: 0.84rem;
	background: var(--white, #fff);
}

.filter-select {
	padding: 0.36rem 0.55rem;
	border-radius: 6px;
	border: 1px solid var(--grey-300, #cbd5e1);
	font-size: 0.82rem;
	background: var(--white, #fff);
}

.table-scroll {
	overflow-x: auto;
	border: 1px solid #087E75;
	border-radius: 6px;
}

.tracker-table {
	inline-size: 100%;
	border-collapse: collapse;
	font-size: 0.84rem;
	text-align: start;

	thead th {
		background: #087E75;
		color: #ffffff;
		font-weight: 700;
		padding: 0.55rem 0.65rem;
		border-inline-end: 1px solid rgba(255, 255, 255, 0.16);
		white-space: nowrap;

		&:last-child {
			border-inline-end: none;
		}
	}

	tbody td {
		padding: 0.48rem 0.65rem;
		border-block-start: 1px solid #E2E8F0;
		border-inline-end: 1px solid #E2E8F0;
		vertical-align: middle;

		&:last-child {
			border-inline-end: none;
		}
	}

	tbody tr:nth-child(even) {
		background: #F8FAFC;
	}

	tbody tr:hover {
		background: #F0FDFA;
	}
}

.col-sl { inline-size: 48px; text-align: center; color: var(--grey-500); }
.col-project { min-inline-size: 130px; font-weight: 600; color: #0f172a; }
.col-task { min-inline-size: 240px; }
.col-owner { min-inline-size: 110px; color: #334155; }
.col-status { min-inline-size: 115px; white-space: nowrap; }
.col-priority { min-inline-size: 90px; white-space: nowrap; }
.col-target-date {
	min-inline-size: 118px;
	white-space: nowrap;
	color: #334155;
	font-size: 0.8rem;
	font-weight: 500;

	&.is-overdue-date {
		color: #dc2626;
		font-weight: 700;
	}

	&.is-soon-date {
		color: #d97706;
		font-weight: 700;
	}
}
.col-comment { min-inline-size: 185px; color: #334155; font-size: 0.8rem; }
.comment-by { color: #087E75; }
.remark-fallback { color: #475569; }
.muted-dash { color: #94a3b8; }

.task-link {
	color: #1E293B;
	font-weight: 500;
	text-decoration: none;

	&:hover {
		color: #087E75;
		text-decoration: underline;
	}
}

.status-pill {
	font-size: 0.72rem;
	font-weight: 700;
	padding: 0.15rem 0.55rem;
	border-radius: 999px;
	display: inline-block;

	&.status-pending { background: #f1f5f9; color: #475569; }
	&.status-in_progress { background: #bbf7d0; color: #166534; }
	&.status-on_hold { background: #fef3c7; color: #b45309; }
	&.status-pending_approval { background: #ede9fe; color: #6d28d9; }
	&.status-completed { background: #dcfce7; color: #15803d; }
}

.priority-pill {
	font-size: 0.72rem;
	font-weight: 600;

	&.priority-high { color: #b91c1c; }
	&.priority-medium { color: #b45309; }
	&.priority-low { color: #0369a1; }
	&.priority-unset { color: #94a3b8; }
}

.empty-cell {
	text-align: center;
	padding: 1.5rem !important;
	color: var(--grey-500);
}

.pagination-bar {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 0.65rem;
	padding-block-start: 0.25rem;
}

.page-btn {
	border: 1px solid var(--grey-300, #cbd5e1);
	background: var(--white, #fff);
	color: var(--grey-700, #334155);
	border-radius: 6px;
	padding: 0.28rem 0.7rem;
	font-size: 0.8rem;
	font-weight: 600;
	cursor: pointer;

	&:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}

	&.is-link {
		border-color: transparent;
		color: #087E75;
	}
}

.page-info {
	font-size: 0.8rem;
	color: var(--grey-600, #475569);
}
</style>
