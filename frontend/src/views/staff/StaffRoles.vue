<template>
	<div class="staff-roles-page">
		<div class="page-header">
			<h1 class="title">
				Staff &amp; Roles
			</h1>
			<p class="subtitle">
				<strong>Owner / Admin</strong> has full access, assigns tasks to anyone, manages roles,
				and links Employees to their Manager.
				<strong>Managers</strong> manage their Employees' tasks, due dates, holds, and completion approvals.
				<strong>Employees</strong> add and delete their own tasks and work on assigned tasks.
			</p>
		</div>

		<Message
			v-if="errorMessage"
			variant="danger"
			class="mbe-4"
		>
			{{ errorMessage }}
		</Message>

		<Card :padding="false">
			<Loading
				v-if="loading"
				variant="small"
				class="p-4"
			/>
			<div
				v-else-if="staff.length === 0"
				class="empty-state"
			>
				No staff accounts found yet.
			</div>
			<ul
				v-else
				class="staff-list"
			>
				<li
					v-for="member in staff"
					:key="member.id"
					class="staff-row"
				>
					<div class="staff-identity">
						<div
							class="staff-avatar"
							:class="`avatar-${member.role}`"
						>
							{{ initialFor(member) }}
						</div>
						<div class="staff-info">
							<div class="staff-name-line">
								<span class="staff-name">{{ member.name || member.username }}</span>
								<RoleBadge
									:role="member.role"
									show-staff
								/>
								<span
									v-if="member.id === authStore.info?.id"
									class="you-tag"
								>(You)</span>
							</div>
							<span class="staff-username">
								@{{ member.username }}
								<template v-if="member.role === 'staff' && member.manager_name">
									· Reports to {{ member.manager_name }}
								</template>
							</span>
						</div>
					</div>

					<div
						v-if="authStore.isOwnerAdmin"
						class="staff-actions"
					>
						<select
							v-if="member.role === 'staff'"
							class="role-select"
							:value="member.manager_id || 0"
							:disabled="updatingId === member.id"
							aria-label="Reporting Manager"
							@change="setManager(member, Number(($event.target as HTMLSelectElement).value))"
						>
							<option :value="0">
								No Manager
							</option>
							<option
								v-for="mgr in managers"
								:key="mgr.id"
								:value="mgr.id"
							>
								Manager: {{ mgr.name || mgr.username }}
							</option>
						</select>
						<select
							class="role-select"
							:value="member.role"
							:disabled="updatingId === member.id"
							aria-label="Role"
							@change="setRole(member, ($event.target as HTMLSelectElement).value as RoleType)"
						>
							<option value="admin">
								Owner / Admin
							</option>
							<option value="manager">
								Manager
							</option>
							<option value="staff">
								Employee
							</option>
						</select>
					</div>
				</li>
			</ul>
		</Card>

		<p
			v-if="!authStore.isOwnerAdmin"
			class="readonly-note"
		>
			Only the <strong>Owner / Admin</strong> can change user roles or assign reporting Managers.
		</p>
	</div>
</template>

<script setup lang="ts">
import {computed, onMounted, ref} from 'vue'
import Card from '@/components/misc/Card.vue'
import Loading from '@/components/misc/Loading.vue'
import Message from '@/components/misc/Message.vue'
import RoleBadge from '@/components/misc/RoleBadge.vue'
import {useAuthStore} from '@/stores/auth'
import {useTitle} from '@/composables/useTitle'
import {getToken} from '@/helpers/auth'
import {success} from '@/message'

type RoleType = 'admin' | 'manager' | 'staff'
type StaffMember = {
	id: number,
	username: string,
	name: string,
	role: RoleType,
	manager_id?: number,
	manager_name?: string,
}

useTitle('Staff & Roles')

const authStore = useAuthStore()
const staff = ref<StaffMember[]>([])
const loading = ref(true)
const errorMessage = ref('')
const updatingId = ref<number | null>(null)

const managers = computed(() => staff.value.filter(m => m.role === 'manager'))

function initialFor(member: StaffMember) {
	return (member.name || member.username || '?').slice(0, 1).toUpperCase()
}

function apiUrl(path: string) {
	const base = (window.API_URL || '').replace(/\/+$/, '')
	return `${base}${path}`
}

async function fetchStaff() {
	loading.value = true
	errorMessage.value = ''
	try {
		const res = await fetch(apiUrl('/api/v2/staff'), {
			headers: {Authorization: `Bearer ${getToken()}`},
		})
		if (!res.ok) {
			throw new Error(`Could not load staff list (HTTP ${res.status}).`)
		}
		const data = await res.json()
		staff.value = data.items ?? []
	} catch (e) {
		errorMessage.value = e instanceof Error ? e.message : 'Failed to load staff list.'
	} finally {
		loading.value = false
	}
}

async function setRole(member: StaffMember, newRole: RoleType) {
	updatingId.value = member.id
	errorMessage.value = ''
	try {
		const res = await fetch(apiUrl(`/api/v2/staff/${member.id}/role`), {
			method: 'PATCH',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({role: newRole}),
		})
		const body = await res.json().catch(() => ({}))
		if (!res.ok) {
			throw new Error(body.detail || body.title || `Failed to update role (HTTP ${res.status}).`)
		}
		await fetchStaff()
		success({message: `${member.name || member.username} is now ${newRole === 'admin' ? 'Owner / Admin' : newRole === 'manager' ? 'a Manager' : 'an Employee'}.`})
		if (member.id === authStore.info?.id) {
			await authStore.refreshUserInfo()
		}
	} catch (e) {
		errorMessage.value = e instanceof Error ? e.message : 'Failed to update role.'
	} finally {
		updatingId.value = null
	}
}

async function setManager(member: StaffMember, managerId: number) {
	updatingId.value = member.id
	errorMessage.value = ''
	try {
		const res = await fetch(apiUrl(`/api/v2/staff/${member.id}/manager`), {
			method: 'PATCH',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({manager_id: managerId > 0 ? managerId : null}),
		})
		const body = await res.json().catch(() => ({}))
		if (!res.ok) {
			throw new Error(body.detail || body.title || `Failed to update manager (HTTP ${res.status}).`)
		}
		await fetchStaff()
		success({message: 'Reporting manager updated.'})
	} catch (e) {
		errorMessage.value = e instanceof Error ? e.message : 'Failed to update manager.'
	} finally {
		updatingId.value = null
	}
}

onMounted(fetchStaff)
</script>

<style lang="scss" scoped>
.staff-roles-page {
	max-inline-size: 860px;
	margin-inline: auto;
	padding-block-end: 2rem;
}

.page-header {
	margin-block-end: 1.5rem;
}

.title {
	font-size: 1.75rem;
	font-weight: 700;
	margin-block-end: 0.35rem;
}

.subtitle {
	color: var(--grey-500);
	font-size: 0.92rem;
	line-height: 1.5;
}

.empty-state {
	padding: 2rem;
	text-align: center;
	color: var(--grey-500);
}

.staff-list {
	list-style: none;
	margin: 0;
	padding: 0;
}

.staff-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 1rem;
	flex-wrap: wrap;
	padding: 1rem 1.25rem;
	border-block-end: 1px solid var(--grey-100);

	&:last-child {
		border-block-end: none;
	}
}

.staff-identity {
	display: flex;
	align-items: center;
	gap: 0.85rem;
	min-inline-size: 0;
}

.staff-avatar {
	inline-size: 40px;
	block-size: 40px;
	border-radius: 100%;
	background: #e0f2fe;
	color: #0369a1;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	font-weight: 700;
	font-size: 1rem;
	flex-shrink: 0;

	&.avatar-admin {
		background: #fef3c7;
		color: #92400e;
	}

	&.avatar-manager {
		background: #ede9fe;
		color: #5b21b6;
	}
}

.staff-info {
	display: flex;
	flex-direction: column;
	min-inline-size: 0;
}

.staff-name-line {
	display: flex;
	align-items: center;
	gap: 0.5rem;
	flex-wrap: wrap;
}

.staff-name {
	font-weight: 600;
}

.you-tag {
	font-size: 0.8rem;
	color: var(--grey-400);
}

.staff-username {
	font-size: 0.82rem;
	color: var(--grey-500);
}

.staff-actions {
	display: flex;
	align-items: center;
	gap: 0.5rem;
	flex-wrap: wrap;
	flex-shrink: 0;
}

.role-select {
	padding: 0.35rem 0.65rem;
	border-radius: 7px;
	border: 1px solid var(--grey-300, #cbd5e1);
	background: var(--white, #fff);
	font-size: 0.84rem;
	color: var(--text, #1e293b);
}

.readonly-note {
	margin-block-start: 1rem;
	font-size: 0.88rem;
	color: var(--grey-500);
}
</style>
