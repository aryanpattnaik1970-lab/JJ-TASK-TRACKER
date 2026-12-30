<template>
	<div class="team-overview-page">
		<div class="page-header">
			<h1 class="title">
				{{ authStore.isOwnerAdmin ? 'Owner Overview' : 'My Team View' }}
			</h1>
			<p class="subtitle">
				{{ authStore.isOwnerAdmin
					? 'See every Manager, their Employees, and every task assigned across JJ TaskFlow.'
					: 'See all Employees reporting to you and every task assigned to them at a glance.' }}
			</p>
		</div>

		<Message
			v-if="!authStore.isManagerOrAdmin"
			variant="danger"
		>
			This page is only available to Managers and Owner / Admin.
		</Message>

		<Message
			v-else-if="errorMessage"
			variant="danger"
			class="mbe-4"
		>
			{{ errorMessage }}
		</Message>

		<Loading
			v-else-if="loading"
			variant="small"
			class="p-4"
		/>

		<template v-else-if="data">
			<!-- MANAGER VIEW -->
			<template v-if="data.role === 'manager'">
				<Card
					v-if="(data.employees?.length ?? 0) === 0"
					class="p-4"
				>
					No employees are assigned to you yet. Ask your Owner / Admin to link employees on Staff &amp; Roles.
				</Card>
				<div
					v-else
					class="employee-grid"
				>
					<Card
						v-for="group in data.employees"
						:key="group.employee.id"
						class="employee-card"
					>
						<div class="person-header">
							<span class="person-avatar">{{ initialFor(group.employee) }}</span>
							<div>
								<div class="person-name">
									{{ group.employee.name || group.employee.username }}
									<RoleBadge
										:role="group.employee.role"
										show-staff
									/>
								</div>
								<div class="person-meta">
									{{ group.tasks.length }} task{{ group.tasks.length === 1 ? '' : 's' }}
								</div>
							</div>
						</div>
						<ul
							v-if="group.tasks.length > 0"
							class="task-mini-list"
						>
							<li
								v-for="task in group.tasks"
								:key="task.id"
								class="task-mini-row"
							>
								<RouterLink
									:to="{name: 'task.detail', params: {id: task.id}}"
									class="task-mini-link"
								>
									<span
										class="status-pill"
										:class="`status-${task.workflow_status}`"
									>{{ statusLabel(task.workflow_status) }}</span>
									<span class="task-mini-title">{{ task.title }}</span>
									<span
										v-if="task.due_date"
										class="task-mini-due"
										:class="{'is-overdue': task.is_overdue}"
									>{{ formatDue(task.due_date) }}</span>
								</RouterLink>
							</li>
						</ul>
						<p
							v-else
							class="empty-mini"
						>
							No tasks assigned yet.
						</p>
					</Card>
				</div>
			</template>

			<!-- OWNER / ADMIN VIEW -->
			<template v-else>
				<div class="managers-stack">
					<section
						v-for="mg in data.managers"
						:key="mg.manager.id"
						class="manager-section"
					>
						<div class="manager-banner">
							<span class="person-avatar is-manager">{{ initialFor(mg.manager) }}</span>
							<div>
								<div class="person-name">
									{{ mg.manager.name || mg.manager.username }}
									<RoleBadge :role="mg.manager.role" />
								</div>
								<div class="person-meta">
									{{ mg.employees.length }} employee{{ mg.employees.length === 1 ? '' : 's' }}
								</div>
							</div>
						</div>

						<div class="employee-grid">
							<Card
								v-for="group in mg.employees"
								:key="group.employee.id"
								class="employee-card"
							>
								<div class="person-header">
									<span class="person-avatar">{{ initialFor(group.employee) }}</span>
									<div>
										<div class="person-name">
											{{ group.employee.name || group.employee.username }}
										</div>
										<div class="person-meta">
											{{ group.tasks.length }} task{{ group.tasks.length === 1 ? '' : 's' }}
										</div>
									</div>
								</div>
								<ul
									v-if="group.tasks.length > 0"
									class="task-mini-list"
								>
									<li
										v-for="task in group.tasks"
										:key="task.id"
										class="task-mini-row"
									>
										<RouterLink
											:to="{name: 'task.detail', params: {id: task.id}}"
											class="task-mini-link"
										>
											<span
												class="status-pill"
												:class="`status-${task.workflow_status}`"
											>{{ statusLabel(task.workflow_status) }}</span>
											<span class="task-mini-title">{{ task.title }}</span>
											<span
												v-if="task.due_date"
												class="task-mini-due"
												:class="{'is-overdue': task.is_overdue}"
											>{{ formatDue(task.due_date) }}</span>
										</RouterLink>
									</li>
								</ul>
								<p
									v-else
									class="empty-mini"
								>
									No tasks assigned yet.
								</p>
							</Card>
						</div>
					</section>

					<section
						v-if="(data.admin_direct_tasks?.length ?? 0) > 0"
						class="manager-section"
					>
						<h2 class="section-heading">
							Tasks Created by Owner / Admin ({{ data.admin_direct_tasks?.length }})
						</h2>
						<Card>
							<ul class="task-mini-list">
								<li
									v-for="task in data.admin_direct_tasks"
									:key="task.id"
									class="task-mini-row"
								>
									<RouterLink
										:to="{name: 'task.detail', params: {id: task.id}}"
										class="task-mini-link"
									>
										<span
											class="status-pill"
											:class="`status-${task.workflow_status}`"
										>{{ statusLabel(task.workflow_status) }}</span>
										<span class="task-mini-title">{{ task.title }}</span>
										<span class="task-mini-assignees">
											{{ task.assignees.map(a => a.name || a.username).join(', ') || 'Unassigned' }}
										</span>
									</RouterLink>
								</li>
							</ul>
						</Card>
					</section>
				</div>
			</template>
		</template>
	</div>
</template>

<script setup lang="ts">
import {onMounted, ref} from 'vue'
import Card from '@/components/misc/Card.vue'
import Loading from '@/components/misc/Loading.vue'
import Message from '@/components/misc/Message.vue'
import RoleBadge from '@/components/misc/RoleBadge.vue'
import {useAuthStore} from '@/stores/auth'
import {useTitle} from '@/composables/useTitle'
import {getToken} from '@/helpers/auth'

type Person = {id: number, username: string, name: string, role: string}
type TaskItem = {
	id: number,
	title: string,
	workflow_status: string,
	due_date?: string,
	is_overdue: boolean,
	assignees: Person[],
}
type EmployeeGroup = {employee: Person, tasks: TaskItem[]}
type ManagerGroup = {manager: Person, employees: EmployeeGroup[], own_tasks: TaskItem[]}
type TeamOverviewData = {
	role: string,
	employees?: EmployeeGroup[],
	managers?: ManagerGroup[],
	unassigned_employees?: EmployeeGroup[],
	admin_direct_tasks?: TaskItem[],
}

const authStore = useAuthStore()
useTitle(authStore.isOwnerAdmin ? 'Owner Overview' : 'My Team View')

const data = ref<TeamOverviewData | null>(null)
const loading = ref(true)
const errorMessage = ref('')

function initialFor(p: Person) {
	return (p.name || p.username || '?').slice(0, 1).toUpperCase()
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

function formatDue(iso: string) {
	return new Date(iso).toLocaleDateString(undefined, {day: 'numeric', month: 'short'})
}

function apiUrl(path: string) {
	const base = (window.API_URL || '').replace(/\/+$/, '')
	return `${base}${path}`
}

onMounted(async () => {
	if (!authStore.isManagerOrAdmin) {
		loading.value = false
		return
	}
	try {
		const res = await fetch(apiUrl('/api/v2/team-overview'), {
			headers: {Authorization: `Bearer ${getToken()}`},
		})
		if (!res.ok) throw new Error(`Could not load team view (HTTP ${res.status}).`)
		data.value = await res.json()
	} catch (e) {
		errorMessage.value = e instanceof Error ? e.message : 'Failed to load team view.'
	} finally {
		loading.value = false
	}
})
</script>

<style scoped lang="scss">
.team-overview-page {
	max-inline-size: 1080px;
	margin-inline: auto;
	padding-block-end: 2rem;
}

.page-header {
	margin-block-end: 1.5rem;
}

.title {
	font-size: 1.75rem;
	font-weight: 700;
	margin-block-end: 0.3rem;
}

.subtitle {
	color: var(--grey-500);
	font-size: 0.95rem;
}

.managers-stack {
	display: flex;
	flex-direction: column;
	gap: 1.5rem;
}

.manager-section {
	display: flex;
	flex-direction: column;
	gap: 0.75rem;
}

.manager-banner {
	display: flex;
	align-items: center;
	gap: 0.75rem;
	padding: 0.75rem 1rem;
	border-radius: 10px;
	background: #f5f3ff;
	border: 1px solid #ddd6fe;
}

.section-heading {
	font-size: 1.05rem;
	font-weight: 700;
	margin: 0;
}

.employee-grid {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(290px, 1fr));
	gap: 0.9rem;
}

.employee-card {
	padding: 1rem;
}

.person-header {
	display: flex;
	align-items: center;
	gap: 0.65rem;
	margin-block-end: 0.75rem;
}

.person-avatar {
	inline-size: 36px;
	block-size: 36px;
	border-radius: 100%;
	background: #e0f2fe;
	color: #0369a1;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	font-weight: 700;
	flex-shrink: 0;

	&.is-manager {
		background: #ede9fe;
		color: #5b21b6;
	}
}

.person-name {
	font-weight: 700;
	display: flex;
	align-items: center;
	gap: 0.45rem;
}

.person-meta {
	font-size: 0.78rem;
	color: var(--grey-500);
}

.task-mini-list {
	list-style: none;
	margin: 0;
	padding: 0;
	display: flex;
	flex-direction: column;
	gap: 0.35rem;
}

.task-mini-row {
	border-radius: 6px;

	&:hover {
		background: rgba(15, 23, 42, 0.04);
	}
}

.task-mini-link {
	display: flex;
	align-items: center;
	gap: 0.5rem;
	padding: 0.38rem 0.45rem;
	color: inherit;
	text-decoration: none;
}

.task-mini-title {
	font-size: 0.86rem;
	font-weight: 500;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	flex: 1 1 auto;
}

.task-mini-due,
.task-mini-assignees {
	font-size: 0.74rem;
	color: var(--grey-500);
	flex-shrink: 0;

	&.is-overdue {
		color: #dc2626;
		font-weight: 700;
	}
}

.empty-mini {
	font-size: 0.84rem;
	color: var(--grey-400);
	margin: 0;
}

.status-pill {
	font-size: 0.68rem;
	font-weight: 700;
	padding: 0.12rem 0.45rem;
	border-radius: 999px;
	white-space: nowrap;
	flex-shrink: 0;

	&.status-pending { background: #f1f5f9; color: #475569; }
	&.status-in_progress { background: #dbeafe; color: #1d4ed8; }
	&.status-on_hold { background: #fef3c7; color: #b45309; }
	&.status-pending_approval { background: #ede9fe; color: #6d28d9; }
	&.status-completed { background: #d1fae5; color: #047857; }
}
</style>
