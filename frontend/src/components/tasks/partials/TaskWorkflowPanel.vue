<template>
	<div class="workflow-panel">
		<div class="workflow-row">
			<span class="workflow-label">Status</span>
			<span
				class="status-pill"
				:class="`status-${currentStatus}`"
			>{{ statusLabel(currentStatus) }}</span>

			<div
				v-if="authStore.isManagerOrAdmin"
				class="workflow-controls"
			>
				<select
					class="workflow-select"
					:value="currentStatus === 'pending_approval' ? 'pending' : currentStatus"
					:disabled="busy"
					@change="onStatusSelect(($event.target as HTMLSelectElement).value)"
				>
					<option value="pending">
						Pending
					</option>
					<option value="in_progress">
						In Progress
					</option>
					<option value="on_hold">
						On Hold
					</option>
					<option value="completed">
						Completed
					</option>
				</select>
			</div>
			<div
				v-else
				class="workflow-controls"
			>
				<button
					v-if="currentStatus !== 'in_progress' && currentStatus !== 'completed' && currentStatus !== 'pending_approval'"
					type="button"
					class="wf-btn is-progress"
					:disabled="busy"
					@click="changeStatus('in_progress')"
				>
					Mark In Progress
				</button>
				<button
					v-if="currentStatus !== 'completed' && currentStatus !== 'pending_approval'"
					type="button"
					class="wf-btn is-complete"
					:disabled="busy"
					@click="changeStatus('completed')"
				>
					{{ isOwnTask ? 'Mark Completed' : 'Submit for Approval' }}
				</button>
			</div>
		</div>

		<div
			v-if="currentStatus === 'pending_approval' && authStore.isManagerOrAdmin"
			class="approval-banner"
		>
			<span>Employee requested to mark this task as <strong>Completed</strong>.</span>
			<div class="approval-actions">
				<input
					v-model="noteText"
					type="text"
					class="note-input"
					placeholder="Optional note…"
				>
				<button
					type="button"
					class="wf-btn is-approve"
					:disabled="busy"
					@click="sendApproval('approve')"
				>
					Approve
				</button>
				<button
					type="button"
					class="wf-btn is-sendback"
					:disabled="busy"
					@click="sendApproval('send_back')"
				>
					Send Back
				</button>
			</div>
		</div>

		<div
			v-else-if="currentStatus === 'pending_approval'"
			class="waiting-banner"
		>
			Waiting for your Manager / Owner approval to mark this task Completed.
		</div>

		<div
			v-if="approvalNote"
			class="note-banner"
		>
			<strong>Manager note:</strong> {{ approvalNote }}
		</div>

		<div
			v-if="authStore.isManagerOrAdmin"
			class="extend-row"
		>
			<span class="workflow-label">Extend due date</span>
			<input
				v-model="extendDate"
				type="date"
				class="workflow-date"
			>
			<button
				type="button"
				class="wf-btn is-secondary"
				:disabled="busy || !extendDate"
				@click="extendDue"
			>
				Update Date
			</button>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useAuthStore} from '@/stores/auth'
import {getToken} from '@/helpers/auth'
import {error, success} from '@/message'

const props = defineProps<{
	taskId: number,
	workflowStatus?: string,
	approvalNote?: string,
	done?: boolean,
	dueDate?: string,
	createdById?: number,
}>()

const emit = defineEmits<{
	updated: [payload: {workflow_status: string, done: boolean, due_date?: string, approval_note?: string}],
}>()

const authStore = useAuthStore()
const busy = ref(false)
const noteText = ref('')
const extendDate = ref('')

const currentStatus = computed(() => {
	if (props.done) return 'completed'
	return props.workflowStatus || 'pending'
})

const isOwnTask = computed(() => props.createdById === authStore.info?.id)

watch(() => props.dueDate, (val) => {
	if (val && new Date(val).getFullYear() > 1900) {
		extendDate.value = new Date(val).toISOString().slice(0, 10)
	}
}, {immediate: true})

function statusLabel(status: string) {
	switch (status) {
	case 'in_progress': return 'In Progress'
	case 'on_hold': return 'On Hold'
	case 'pending_approval': return 'Pending Approval'
	case 'completed': return 'Completed'
	default: return 'Pending'
	}
}

function apiUrl(path: string) {
	const base = (window.API_URL || '').replace(/\/+$/, '')
	return `${base}${path}`
}

async function onStatusSelect(val: string) {
	await changeStatus(val)
}

async function changeStatus(status: string) {
	busy.value = true
	try {
		const res = await fetch(apiUrl(`/api/v2/tasks/${props.taskId}/workflow`), {
			method: 'PATCH',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({status}),
		})
		const body = await res.json().catch(() => ({}))
		if (!res.ok) {
			error({message: body.detail || body.title || 'Could not update task status.'})
			return
		}
		if (body.workflow_status === 'pending_approval') {
			success({message: 'Submitted for Manager approval.'})
		} else {
			success({message: `Status updated to ${statusLabel(body.workflow_status)}.`})
		}
		emit('updated', body)
	} finally {
		busy.value = false
	}
}

async function sendApproval(action: 'approve' | 'send_back') {
	busy.value = true
	try {
		const res = await fetch(apiUrl(`/api/v2/tasks/${props.taskId}/approval`), {
			method: 'POST',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({action, note: noteText.value.trim()}),
		})
		const body = await res.json().catch(() => ({}))
		if (!res.ok) {
			error({message: body.detail || body.title || 'Could not update approval.'})
			return
		}
		noteText.value = ''
		success({message: action === 'approve' ? 'Approved and marked Completed.' : 'Sent back to In Progress.'})
		emit('updated', body)
	} finally {
		busy.value = false
	}
}

async function extendDue() {
	if (!extendDate.value) return
	busy.value = true
	try {
		const res = await fetch(apiUrl(`/api/v2/tasks/${props.taskId}/extend-due`), {
			method: 'PATCH',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({due_date: extendDate.value}),
		})
		const body = await res.json().catch(() => ({}))
		if (!res.ok) {
			error({message: body.detail || body.title || 'Could not extend due date.'})
			return
		}
		success({message: 'Due date updated.'})
		emit('updated', body)
	} finally {
		busy.value = false
	}
}
</script>

<style scoped lang="scss">
.workflow-panel {
	background: var(--grey-100, #f8fafc);
	border: 1px solid var(--grey-200, #e2e8f0);
	border-radius: 10px;
	padding: 0.75rem 0.9rem;
	margin-block: 0.75rem 1rem;
	display: flex;
	flex-direction: column;
	gap: 0.65rem;
}

.workflow-row,
.extend-row {
	display: flex;
	align-items: center;
	gap: 0.6rem;
	flex-wrap: wrap;
}

.workflow-label {
	font-size: 0.8rem;
	font-weight: 700;
	color: var(--grey-600, #475569);
}

.workflow-controls {
	margin-inline-start: auto;
	display: flex;
	gap: 0.45rem;
	flex-wrap: wrap;
}

.workflow-select,
.workflow-date,
.note-input {
	padding: 0.3rem 0.55rem;
	border-radius: 6px;
	border: 1px solid var(--grey-300, #cbd5e1);
	background: var(--white, #fff);
	font-size: 0.82rem;
}

.status-pill {
	font-size: 0.74rem;
	font-weight: 700;
	padding: 0.16rem 0.55rem;
	border-radius: 999px;

	&.status-pending { background: #e2e8f0; color: #334155; }
	&.status-in_progress { background: #dbeafe; color: #1d4ed8; }
	&.status-on_hold { background: #fef3c7; color: #b45309; }
	&.status-pending_approval { background: #ede9fe; color: #6d28d9; }
	&.status-completed { background: #d1fae5; color: #047857; }
}

.approval-banner {
	background: #faf5ff;
	border: 1px solid #c4b5fd;
	border-radius: 8px;
	padding: 0.6rem 0.75rem;
	font-size: 0.84rem;
	display: flex;
	flex-direction: column;
	gap: 0.5rem;
}

.approval-actions {
	display: flex;
	gap: 0.45rem;
	flex-wrap: wrap;
}

.note-input {
	flex: 1 1 180px;
}

.waiting-banner {
	background: #ede9fe;
	color: #5b21b6;
	border-radius: 8px;
	padding: 0.45rem 0.75rem;
	font-size: 0.82rem;
	font-weight: 600;
}

.note-banner {
	background: #fef3c7;
	color: #92400e;
	border-radius: 8px;
	padding: 0.45rem 0.75rem;
	font-size: 0.82rem;
}

.wf-btn {
	border: none;
	border-radius: 6px;
	padding: 0.32rem 0.7rem;
	font-size: 0.78rem;
	font-weight: 600;
	cursor: pointer;

	&.is-progress { background: #2563eb; color: #fff; }
	&.is-complete, &.is-approve { background: #059669; color: #fff; }
	&.is-sendback, &.is-secondary { background: #e2e8f0; color: #334155; }

	&:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}
}
</style>
