<template>
	<div class="leave-page">
		<div class="leave-header">
			<div>
				<h1 class="leave-title">
					Leave Requests
				</h1>
				<p class="leave-subtitle">
					{{ subtitleText }}
				</p>
			</div>
			<button
				v-if="authStore.isOwnerAdmin"
				type="button"
				class="btn-report"
				@click="reportOpen = true"
			>
				📊 Leave Report
			</button>
		</div>

		<!-- ON LEAVE TODAY BANNER -->
		<div
			class="today-banner"
			:class="{'has-people': summary.on_leave_today.length > 0}"
		>
			<div class="today-label">
				<span aria-hidden="true">🌴</span>
				<strong>On Leave Today</strong>
			</div>
			<div
				v-if="summary.on_leave_today.length === 0"
				class="today-empty"
			>
				Everyone is available today — no one is on approved leave.
			</div>
			<div
				v-else
				class="today-chips"
			>
				<span
					v-for="person in summary.on_leave_today"
					:key="`today-${person.user_id}`"
					class="today-chip"
				>
					<strong>{{ person.user_name }}</strong>
					<span class="chip-type">{{ leaveTypeLabel(person.leave_type) }}</span>
					<span class="chip-role">{{ roleLabel(person.user_role) }}</span>
				</span>
			</div>
		</div>

		<!-- LEAVE REPORT DIALOG (Owner / Admin) -->
		<div
			v-if="reportOpen && authStore.isOwnerAdmin"
			class="report-backdrop"
			@click.self="reportOpen = false"
		>
			<div
				class="report-modal"
				role="dialog"
				aria-modal="true"
				aria-labelledby="leave-report-title"
			>
				<div class="report-header">
					<div>
						<h2
							id="leave-report-title"
							class="report-title"
						>
							Leave Report Summary
						</h2>
						<p class="report-sub">
							Track total leaves and approved days taken by each person.
						</p>
					</div>
					<button
						type="button"
						class="report-close"
						aria-label="Close report"
						@click="reportOpen = false"
					>
						✕
					</button>
				</div>

				<div class="report-toolbar">
					<label class="report-filter">
						<span>Month:</span>
						<select
							v-model="reportMonth"
							class="form-control"
						>
							<option value="all">All Time</option>
							<option
								v-for="m in reportMonthOptions"
								:key="m.value"
								:value="m.value"
							>
								{{ m.label }}
							</option>
						</select>
					</label>
					<button
						type="button"
						class="btn-download"
						:disabled="reportRows.length === 0"
						@click="downloadReportCSV"
					>
						⬇ Download CSV
					</button>
				</div>

				<div class="report-body">
					<div
						v-if="reportRows.length === 0"
						class="empty-state"
					>
						No leave records found for this selection.
					</div>
					<div
						v-else
						class="table-scroll"
					>
						<table class="leave-table">
							<thead>
								<tr>
									<th>Name</th>
									<th>Role</th>
									<th>Approved Requests</th>
									<th>Approved Days</th>
									<th>Pending</th>
									<th>Rejected</th>
									<th>Casual</th>
									<th>Sick</th>
									<th>Half Day</th>
									<th>Personal</th>
								</tr>
							</thead>
							<tbody>
								<tr
									v-for="r in reportRows"
									:key="r.user_id"
								>
									<td><strong>{{ r.user_name }}</strong></td>
									<td>{{ roleLabel(r.user_role) }}</td>
									<td class="col-days">{{ r.approved_count }}</td>
									<td class="col-days report-highlight">{{ formatDays(r.approved_days) }}</td>
									<td class="col-days">{{ r.pending_count }}</td>
									<td class="col-days">{{ r.rejected_count }}</td>
									<td class="col-days">{{ formatDays(r.casual_days) }}</td>
									<td class="col-days">{{ formatDays(r.sick_days) }}</td>
									<td class="col-days">{{ formatDays(r.half_day_days) }}</td>
									<td class="col-days">{{ formatDays(r.personal_days) }}</td>
								</tr>
							</tbody>
						</table>
					</div>
				</div>
			</div>
		</div>

		<div class="kpi-grid">
			<div
				v-if="!authStore.isOwnerAdmin"
				class="kpi-card is-quota"
				:class="{'is-quota-low': summary.my_left_days <= 0}"
			>
				<span class="kpi-label">Leaves Left ({{ formatMonthLabel(summary.current_month) }})</span>
				<strong class="kpi-value">{{ formatDays(summary.my_left_days) }} / {{ formatDays(summary.monthly_quota) }}</strong>
				<span class="kpi-sub">{{ formatDays(summary.my_used_days) }} used · {{ formatDays(summary.my_pending_days) }} pending</span>
			</div>
			<div class="kpi-card is-pending">
				<span class="kpi-label">Pending</span>
				<strong class="kpi-value">{{ summary.pending_count }}</strong>
			</div>
			<div class="kpi-card is-approved">
				<span class="kpi-label">Approved</span>
				<strong class="kpi-value">{{ summary.approved_count }}</strong>
			</div>
			<div class="kpi-card is-rejected">
				<span class="kpi-label">Rejected</span>
				<strong class="kpi-value">{{ summary.rejected_count }}</strong>
			</div>
			<div class="kpi-card is-days">
				<span class="kpi-label">Approved Days</span>
				<strong class="kpi-value">{{ formatDays(summary.total_approved_days) }}</strong>
			</div>
		</div>

		<!-- ADMIN: MONTHLY STAFF LEAVE BALANCES -->
		<div
			v-if="authStore.isOwnerAdmin && summary.staff_balances.length > 0"
			class="leave-card"
		>
			<div class="table-header">
				<div>
					<h2 class="card-title">
						Monthly Leave Balances (2 Days / Month)
					</h2>
					<p class="balance-hint">
						See how many monthly leaves each Employee and Manager has left in {{ formatMonthLabel(balanceMonth) }}.
					</p>
				</div>
				<label class="report-filter">
					<span>Month:</span>
					<input
						v-model="balanceMonth"
						type="month"
						class="form-control"
						@change="fetchLeaves"
					>
				</label>
			</div>
			<div class="table-scroll">
				<table class="leave-table">
					<thead>
						<tr>
							<th>Name</th>
							<th>Role</th>
							<th>Monthly Limit</th>
							<th>Approved Used</th>
							<th>Pending</th>
							<th>Leaves Left</th>
							<th>Extra (Over Limit)</th>
						</tr>
					</thead>
					<tbody>
						<tr
							v-for="bal in summary.staff_balances"
							:key="`bal-${bal.user_id}`"
						>
							<td><strong>{{ bal.user_name }}</strong></td>
							<td>{{ roleLabel(bal.user_role) }}</td>
							<td class="col-days">{{ formatDays(bal.monthly_quota) }}</td>
							<td class="col-days">{{ formatDays(bal.used_days) }}</td>
							<td class="col-days">{{ formatDays(bal.pending_days) }}</td>
							<td class="col-days">
								<span
									class="left-pill"
									:class="{
										'is-full': bal.left_days >= 2,
										'is-partial': bal.left_days > 0 && bal.left_days < 2,
										'is-zero': bal.left_days <= 0,
									}"
								>
									{{ formatDays(bal.left_days) }} left
								</span>
							</td>
							<td class="col-days">
								<span
									v-if="bal.extra_days > 0"
									class="over-limit-pill"
								>
									+{{ formatDays(bal.extra_days) }} extra
								</span>
								<span
									v-else
									class="muted"
								>—</span>
							</td>
						</tr>
					</tbody>
				</table>
			</div>
		</div>

		<div class="leave-card">
			<h2 class="card-title">
				Apply for Leave
			</h2>
			<form
				class="leave-form"
				@submit.prevent="submitLeave"
			>
				<div class="form-row">
					<label class="form-field">
						<span>Leave Type</span>
						<select
							v-model="form.leave_type"
							class="form-control"
						>
							<option value="casual">Casual Leave</option>
							<option value="sick">Sick Leave</option>
							<option value="half_day">Half Day</option>
							<option value="personal">Personal Leave</option>
						</select>
					</label>

					<label class="form-field">
						<span>From Date</span>
						<input
							v-model="form.from_date"
							type="date"
							class="form-control"
							required
							@change="syncToDate"
						>
					</label>

					<label
						v-if="form.leave_type !== 'half_day'"
						class="form-field"
					>
						<span>To Date</span>
						<input
							v-model="form.to_date"
							type="date"
							class="form-control"
							:min="form.from_date || undefined"
							required
						>
					</label>

					<div class="day-preview">
						<span class="day-preview-label">Duration</span>
						<strong class="day-preview-value">{{ previewDaysLabel }}</strong>
					</div>
				</div>

				<label class="form-field">
					<span>Reason</span>
					<textarea
						v-model="form.reason"
						class="form-control reason-input"
						rows="3"
						maxlength="1000"
						placeholder="Briefly share why you need leave..."
						required
					/>
				</label>

				<div
					v-if="willExceedMonthlyQuota"
					class="over-limit-warning"
				>
					<strong>⚠️ Over Monthly Limit (2 days/month):</strong>
					This request puts you at <strong>{{ formatDays(projectedMonthDays) }}</strong> day(s) in {{ formatMonthLabel(formMonthKey) }}
					(<strong>{{ formatDays(projectedMonthDays - summary.monthly_quota) }}</strong> extra).
					You can still submit it — your Manager / Owner will review and decide.
				</div>

				<p
					v-if="errorMsg"
					class="error-text"
				>
					{{ errorMsg }}
				</p>

				<div class="form-actions">
					<button
						type="submit"
						class="btn-submit"
						:disabled="submitting"
					>
						{{ submitting ? 'Submitting…' : 'Submit Leave Request' }}
					</button>
				</div>
			</form>
		</div>

		<div class="leave-card">
			<div class="table-header">
				<h2 class="card-title">
					{{ listTitle }}
				</h2>
				<div class="filter-tabs">
					<button
						v-for="tab in statusTabs"
						:key="tab.value"
						type="button"
						class="tab-btn"
						:class="{'is-active': activeFilter === tab.value}"
						@click="activeFilter = tab.value"
					>
						{{ tab.label }}
					</button>
				</div>
			</div>

			<div
				v-if="loading"
				class="empty-state"
			>
				Loading leave requests…
			</div>
			<div
				v-else-if="filteredLeaves.length === 0"
				class="empty-state"
			>
				No leave requests found for this view.
			</div>
			<div
				v-else
				class="table-scroll"
			>
				<table class="leave-table">
					<thead>
						<tr>
							<th v-if="authStore.isManagerOrAdmin">Employee</th>
							<th>Type</th>
							<th>Dates</th>
							<th>Days</th>
							<th>Reason</th>
							<th>Status</th>
							<th>Reviewer Note</th>
							<th>Actions</th>
						</tr>
					</thead>
					<tbody>
						<tr
							v-for="item in filteredLeaves"
							:key="item.id"
						>
							<td
								v-if="authStore.isManagerOrAdmin"
								class="col-employee"
							>
								<strong>{{ item.user_name }}</strong>
								<span class="role-hint">{{ roleLabel(item.user_role) }}</span>
							</td>
							<td>
								<span class="type-pill">{{ leaveTypeLabel(item.leave_type) }}</span>
							</td>
							<td class="col-dates">
								{{ formatDateRange(item) }}
							</td>
							<td class="col-days">
								{{ formatDays(item.days) }}
							</td>
							<td class="col-reason">
								{{ item.reason }}
							</td>
							<td>
								<span
									class="status-pill"
									:class="`status-${item.status}`"
								>
									{{ statusLabel(item.status) }}
								</span>
								<span
									v-if="item.over_limit"
									class="over-limit-pill inline-gap"
									title="Exceeds the 2-day monthly leave limit"
								>
									Over Limit
								</span>
							</td>
							<td class="col-note">
								<template v-if="item.reviewed_by_name">
									<div class="note-by">{{ item.reviewed_by_name }}</div>
									<div v-if="item.review_note" class="note-text">{{ item.review_note }}</div>
								</template>
								<span v-else class="muted">—</span>
							</td>
							<td class="col-actions">
								<div
									v-if="item.can_decide && decidingId !== item.id"
									class="action-group"
								>
									<button
										type="button"
										class="btn-approve"
										@click="openDecision(item.id, 'approve')"
									>
										Approve
									</button>
									<button
										type="button"
										class="btn-reject"
										@click="openDecision(item.id, 'reject')"
									>
										Reject
									</button>
								</div>
								<div
									v-else-if="decidingId === item.id"
									class="decision-box"
								>
									<input
										v-model="decisionNote"
										type="text"
										class="note-input"
										:placeholder="decisionAction === 'approve' ? 'Optional approval note…' : 'Optional rejection note…'"
									>
									<div class="action-group">
										<button
											type="button"
											:class="decisionAction === 'approve' ? 'btn-approve' : 'btn-reject'"
											:disabled="busyId === item.id"
											@click="confirmDecision(item.id)"
										>
											Confirm {{ decisionAction === 'approve' ? 'Approve' : 'Reject' }}
										</button>
										<button
											type="button"
											class="btn-cancel-sm"
											@click="cancelDecision"
										>
											Back
										</button>
									</div>
								</div>
								<button
									v-if="item.can_cancel && decidingId !== item.id"
									type="button"
									class="btn-delete"
									:disabled="busyId === item.id"
									@click="cancelLeave(item.id)"
								>
									{{ item.user_id === authStore.user?.id ? 'Cancel' : 'Delete' }}
								</button>
								<span
									v-if="!item.can_decide && !item.can_cancel"
									class="muted"
								>—</span>
							</td>
						</tr>
					</tbody>
				</table>
			</div>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed, onMounted, reactive, ref} from 'vue'
import {useAuthStore} from '@/stores/auth'
import {getToken} from '@/helpers/auth'
import {error as notifyError, success} from '@/message'

type LeaveItem = {
	id: number,
	user_id: number,
	user_name: string,
	user_role: string,
	leave_type: string,
	from_date: string,
	to_date: string,
	days: number,
	reason: string,
	status: 'pending' | 'approved' | 'rejected',
	reviewed_by_id?: number,
	reviewed_by_name?: string,
	review_note?: string,
	reviewed_at?: number,
	created_at: number,
	over_limit?: boolean,
	can_decide: boolean,
	can_cancel: boolean,
}

type OnLeaveTodayItem = {
	user_id: number,
	user_name: string,
	user_role: string,
	leave_type: string,
	from_date: string,
	to_date: string,
}

type StaffBalanceItem = {
	user_id: number,
	user_name: string,
	user_role: string,
	monthly_quota: number,
	used_days: number,
	pending_days: number,
	left_days: number,
	extra_days: number,
}

type LeaveSummary = {
	monthly_quota: number,
	current_month: string,
	my_used_days: number,
	my_pending_days: number,
	my_left_days: number,
	pending_count: number,
	approved_count: number,
	rejected_count: number,
	total_approved_days: number,
	on_leave_today: OnLeaveTodayItem[],
	staff_balances: StaffBalanceItem[],
	leaves: LeaveItem[],
}

const authStore = useAuthStore()
const loading = ref(true)
const submitting = ref(false)
const busyId = ref<number | null>(null)
const errorMsg = ref('')
const activeFilter = ref<'all' | 'pending' | 'approved' | 'rejected'>('all')

const decidingId = ref<number | null>(null)
const decisionAction = ref<'approve' | 'reject'>('approve')
const decisionNote = ref('')
const reportOpen = ref(false)
const reportMonth = ref('all')

function currentMonthISO() {
	const d = new Date()
	return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

const balanceMonth = ref(currentMonthISO())

const summary = reactive<LeaveSummary>({
	monthly_quota: 2,
	current_month: currentMonthISO(),
	my_used_days: 0,
	my_pending_days: 0,
	my_left_days: 2,
	pending_count: 0,
	approved_count: 0,
	rejected_count: 0,
	total_approved_days: 0,
	on_leave_today: [],
	staff_balances: [],
	leaves: [],
})

function todayISO() {
	const d = new Date()
	const yyyy = d.getFullYear()
	const mm = String(d.getMonth() + 1).padStart(2, '0')
	const dd = String(d.getDate()).padStart(2, '0')
	return `${yyyy}-${mm}-${dd}`
}

const form = reactive({
	leave_type: 'casual',
	from_date: todayISO(),
	to_date: todayISO(),
	reason: '',
})

const statusTabs = [
	{value: 'all', label: 'All'},
	{value: 'pending', label: 'Pending'},
	{value: 'approved', label: 'Approved'},
	{value: 'rejected', label: 'Rejected'},
] as const

const subtitleText = computed(() => {
	if (authStore.isOwnerAdmin) return 'Apply for leave or review and approve requests across the whole company.'
	if (authStore.isManager) return 'Apply for leave or approve requests from your team members.'
	return 'Submit a leave request with dates and reason. Your manager will review it.'
})

const listTitle = computed(() => {
	if (authStore.isOwnerAdmin) return 'All Leave Requests'
	if (authStore.isManager) return 'My & Team Leave Requests'
	return 'My Leave History'
})

const previewDays = computed(() => {
	if (form.leave_type === 'half_day') return 0.5
	if (!form.from_date) return 0
	const from = new Date(`${form.from_date}T00:00:00`)
	const to = new Date(`${(form.to_date || form.from_date)}T00:00:00`)
	if (Number.isNaN(from.getTime()) || Number.isNaN(to.getTime()) || to < from) return 0
	return Math.floor((to.getTime() - from.getTime()) / (24 * 60 * 60 * 1000)) + 1
})

const previewDaysLabel = computed(() => {
	if (previewDays.value === 0) return '—'
	if (previewDays.value === 0.5) return '0.5 day'
	return `${previewDays.value} ${previewDays.value === 1 ? 'day' : 'days'}`
})

const filteredLeaves = computed(() => {
	if (activeFilter.value === 'all') return summary.leaves
	return summary.leaves.filter(l => l.status === activeFilter.value)
})

const reportMonthOptions = computed(() => {
	const set = new Set<string>()
	for (const l of summary.leaves) {
		if (l.from_date && l.from_date.length >= 7) {
			set.add(l.from_date.slice(0, 7))
		}
	}
	return Array.from(set)
		.sort((a, b) => b.localeCompare(a))
		.map((ym) => {
			const [yy, mm] = ym.split('-')
			const d = new Date(Number(yy), Number(mm) - 1, 1)
			const label = Number.isNaN(d.getTime())
				? ym
				: d.toLocaleDateString(undefined, {month: 'long', year: 'numeric'})
			return {value: ym, label}
		})
})

type ReportRow = {
	user_id: number,
	user_name: string,
	user_role: string,
	approved_count: number,
	approved_days: number,
	pending_count: number,
	rejected_count: number,
	casual_days: number,
	sick_days: number,
	half_day_days: number,
	personal_days: number,
}

const reportRows = computed<ReportRow[]>(() => {
	const map = new Map<number, ReportRow>()
	for (const item of summary.leaves) {
		if (reportMonth.value !== 'all' && !item.from_date.startsWith(reportMonth.value)) {
			continue
		}
		let row = map.get(item.user_id)
		if (!row) {
			row = {
				user_id: item.user_id,
				user_name: item.user_name,
				user_role: item.user_role,
				approved_count: 0,
				approved_days: 0,
				pending_count: 0,
				rejected_count: 0,
				casual_days: 0,
				sick_days: 0,
				half_day_days: 0,
				personal_days: 0,
			}
			map.set(item.user_id, row)
		}
		if (item.status === 'approved') {
			row.approved_count++
			row.approved_days += item.days
			if (item.leave_type === 'sick') row.sick_days += item.days
			else if (item.leave_type === 'half_day') row.half_day_days += item.days
			else if (item.leave_type === 'personal') row.personal_days += item.days
			else row.casual_days += item.days
		} else if (item.status === 'rejected') {
			row.rejected_count++
		} else {
			row.pending_count++
		}
	}
	return Array.from(map.values()).sort((a, b) => b.approved_days - a.approved_days || a.user_name.localeCompare(b.user_name))
})

function downloadReportCSV() {
	const header = ['Name', 'Role', 'Approved Requests', 'Approved Days', 'Pending', 'Rejected', 'Casual Days', 'Sick Days', 'Half Day Days', 'Personal Days']
	const lines = [header.join(',')]
	for (const r of reportRows.value) {
		lines.push([
			`"${r.user_name.replace(/"/g, '""')}"`,
			`"${roleLabel(r.user_role)}"`,
			r.approved_count,
			formatDays(r.approved_days),
			r.pending_count,
			r.rejected_count,
			formatDays(r.casual_days),
			formatDays(r.sick_days),
			formatDays(r.half_day_days),
			formatDays(r.personal_days),
		].join(','))
	}
	const blob = new Blob([lines.join('\n')], {type: 'text/csv;charset=utf-8;'})
	const url = URL.createObjectURL(blob)
	const a = document.createElement('a')
	a.href = url
	a.download = `jj-taskflow-leave-report-${reportMonth.value}.csv`
	a.click()
	URL.revokeObjectURL(url)
}

function apiUrl(path: string) {
	const base = (window.API_URL || '').replace(/\/+$/, '')
	return `${base}${path}`
}

function syncToDate() {
	if (!form.to_date || form.to_date < form.from_date || form.leave_type === 'half_day') {
		form.to_date = form.from_date
	}
}

function leaveTypeLabel(t: string) {
	switch (t) {
	case 'sick': return 'Sick'
	case 'half_day': return 'Half Day'
	case 'personal': return 'Personal'
	default: return 'Casual'
	}
}

function statusLabel(s: string) {
	switch (s) {
	case 'approved': return 'Approved'
	case 'rejected': return 'Rejected'
	default: return 'Pending'
	}
}

function roleLabel(role: string) {
	if (role === 'admin') return 'Owner / Admin'
	if (role === 'manager') return 'Manager'
	return 'Employee'
}

function formatSingleDate(iso: string) {
	const d = new Date(`${iso}T00:00:00`)
	if (Number.isNaN(d.getTime())) return iso
	return d.toLocaleDateString(undefined, {day: 'numeric', month: 'short', year: 'numeric'})
}

function formatDateRange(item: LeaveItem) {
	if (!item.to_date || item.to_date === item.from_date) {
		return formatSingleDate(item.from_date)
	}
	return `${formatSingleDate(item.from_date)} – ${formatSingleDate(item.to_date)}`
}

function formatDays(n: number) {
	return Number.isInteger(n) ? `${n}` : n.toFixed(1)
}

function formatMonthLabel(ym: string) {
	if (!ym || ym.length < 7) return ym
	const [yy, mm] = ym.slice(0, 7).split('-')
	const d = new Date(Number(yy), Number(mm) - 1, 1)
	if (Number.isNaN(d.getTime())) return ym
	return d.toLocaleDateString(undefined, {month: 'short', year: 'numeric'})
}

const formMonthKey = computed(() => (form.from_date || todayISO()).slice(0, 7))

const projectedMonthDays = computed(() => {
	const myId = authStore.user?.id
	const mk = formMonthKey.value
	let existing = 0
	for (const l of summary.leaves) {
		if (l.user_id !== myId || l.status === 'rejected') continue
		if (l.from_date.startsWith(mk)) {
			existing += l.days
		}
	}
	return existing + previewDays.value
})

const willExceedMonthlyQuota = computed(() => {
	if (authStore.isOwnerAdmin) return false
	return previewDays.value > 0 && projectedMonthDays.value > (summary.monthly_quota || 2)
})

async function fetchLeaves() {
	loading.value = true
	try {
		const monthParam = encodeURIComponent(balanceMonth.value || currentMonthISO())
		const res = await fetch(apiUrl(`/api/v2/leaves?month=${monthParam}`), {
			headers: {Authorization: `Bearer ${getToken()}`},
		})
		if (!res.ok) return
		const data = await res.json()
		summary.monthly_quota = data.monthly_quota ?? 2
		summary.current_month = data.current_month || balanceMonth.value || currentMonthISO()
		summary.my_used_days = data.my_used_days ?? 0
		summary.my_pending_days = data.my_pending_days ?? 0
		summary.my_left_days = data.my_left_days ?? 2
		summary.pending_count = data.pending_count ?? 0
		summary.approved_count = data.approved_count ?? 0
		summary.rejected_count = data.rejected_count ?? 0
		summary.total_approved_days = data.total_approved_days ?? 0
		summary.on_leave_today = Array.isArray(data.on_leave_today) ? data.on_leave_today : []
		summary.staff_balances = Array.isArray(data.staff_balances) ? data.staff_balances : []
		summary.leaves = Array.isArray(data.leaves) ? data.leaves : []
	} finally {
		loading.value = false
	}
}

async function submitLeave() {
	errorMsg.value = ''
	if (!form.reason.trim()) {
		errorMsg.value = 'Please enter a reason for your leave.'
		return
	}
	const toDate = form.leave_type === 'half_day' ? form.from_date : (form.to_date || form.from_date)
	if (toDate < form.from_date) {
		errorMsg.value = 'To Date cannot be before From Date.'
		return
	}
	submitting.value = true
	try {
		const res = await fetch(apiUrl('/api/v2/leaves'), {
			method: 'POST',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({
				leave_type: form.leave_type,
				from_date: form.from_date,
				to_date: toDate,
				reason: form.reason.trim(),
			}),
		})
		if (!res.ok) {
			const errData = await res.json().catch(() => null)
			errorMsg.value = errData?.detail || errData?.title || 'Could not submit leave request.'
			return
		}
		success({message: 'Leave request submitted! Waiting for approval.'})
		form.reason = ''
		form.from_date = todayISO()
		form.to_date = todayISO()
		await fetchLeaves()
	} finally {
		submitting.value = false
	}
}

function openDecision(id: number, action: 'approve' | 'reject') {
	decidingId.value = id
	decisionAction.value = action
	decisionNote.value = ''
}

function cancelDecision() {
	decidingId.value = null
	decisionNote.value = ''
}

async function confirmDecision(id: number) {
	busyId.value = id
	try {
		const res = await fetch(apiUrl(`/api/v2/leaves/${id}/decision`), {
			method: 'POST',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({
				action: decisionAction.value,
				note: decisionNote.value.trim(),
			}),
		})
		if (!res.ok) {
			const errData = await res.json().catch(() => null)
			notifyError({message: errData?.detail || 'Could not update leave request.'})
			return
		}
		success({message: decisionAction.value === 'approve' ? 'Leave approved.' : 'Leave rejected.'})
		decidingId.value = null
		decisionNote.value = ''
		await fetchLeaves()
	} finally {
		busyId.value = null
	}
}

async function cancelLeave(id: number) {
	busyId.value = id
	try {
		const res = await fetch(apiUrl(`/api/v2/leaves/${id}`), {
			method: 'DELETE',
			headers: {Authorization: `Bearer ${getToken()}`},
		})
		if (!res.ok) {
			const errData = await res.json().catch(() => null)
			notifyError({message: errData?.detail || 'Could not cancel leave request.'})
			return
		}
		success({message: 'Leave request removed.'})
		await fetchLeaves()
	} finally {
		busyId.value = null
	}
}

onMounted(fetchLeaves)
</script>

<style scoped lang="scss">
.leave-page {
	max-inline-size: 1120px;
	margin: 0 auto;
	padding: 1.5rem 1.25rem 3rem;
	display: flex;
	flex-direction: column;
	gap: 1.1rem;
}

.leave-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 1rem;
}

.leave-title {
	font-size: 1.55rem;
	font-weight: 700;
	margin: 0;
	color: var(--grey-900, #0f172a);
}

.leave-subtitle {
	font-size: 0.9rem;
	color: var(--grey-500, #64748b);
	margin: 0.25rem 0 0;
}

.kpi-grid {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
	gap: 0.7rem;
}

.kpi-card {
	background: var(--white, #fff);
	border: 1px solid var(--grey-200, #e2e8f0);
	border-radius: 10px;
	padding: 0.75rem 0.95rem;
	display: flex;
	flex-direction: column;
	gap: 0.15rem;
	border-block-start: 3px solid var(--grey-300);

	&.is-pending { border-block-start-color: #d97706; }
	&.is-approved { border-block-start-color: #059669; }
	&.is-rejected { border-block-start-color: #dc2626; }
	&.is-days { border-block-start-color: #2563eb; }
}

.kpi-label {
	font-size: 0.76rem;
	font-weight: 600;
	color: var(--grey-500, #64748b);
}

.kpi-value {
	font-size: 1.45rem;
	color: var(--grey-900, #0f172a);
}

.leave-card {
	background: var(--white, #fff);
	border: 1px solid var(--grey-200, #e2e8f0);
	border-radius: 12px;
	padding: 1.1rem 1.2rem;
	display: flex;
	flex-direction: column;
	gap: 0.85rem;
}

.card-title {
	font-size: 1.05rem;
	font-weight: 700;
	margin: 0;
	color: var(--grey-900, #0f172a);
}

.leave-form {
	display: flex;
	flex-direction: column;
	gap: 0.85rem;
}

.form-row {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
	gap: 0.8rem;
	align-items: end;
}

.form-field {
	display: flex;
	flex-direction: column;
	gap: 0.3rem;
	font-size: 0.82rem;
	font-weight: 600;
	color: var(--grey-700, #334155);
}

.form-control {
	padding: 0.48rem 0.65rem;
	border: 1px solid var(--grey-300, #cbd5e1);
	border-radius: 8px;
	font-size: 0.88rem;
	background: var(--white, #fff);
	color: var(--grey-900, #0f172a);

	&:focus {
		outline: 2px solid rgba(37, 99, 235, 0.25);
		border-color: #2563eb;
	}
}

.reason-input {
	resize: vertical;
	font-family: inherit;
}

.day-preview {
	padding: 0.45rem 0.75rem;
	border-radius: 8px;
	background: #f1f5f9;
	display: flex;
	flex-direction: column;
	gap: 0.05rem;
}

.day-preview-label {
	font-size: 0.72rem;
	font-weight: 600;
	color: #64748b;
}

.day-preview-value {
	font-size: 0.95rem;
	color: #0f172a;
}

.error-text {
	color: #dc2626;
	font-size: 0.84rem;
	font-weight: 600;
	margin: 0;
}

.form-actions {
	display: flex;
	justify-content: flex-end;
}

.btn-submit {
	background: #087E75;
	color: #ffffff;
	border: none;
	border-radius: 8px;
	padding: 0.55rem 1.2rem;
	font-size: 0.9rem;
	font-weight: 600;
	cursor: pointer;

	&:hover:not(:disabled) {
		background: #06655E;
	}

	&:disabled {
		opacity: 0.55;
		cursor: not-allowed;
	}
}

.table-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	flex-wrap: wrap;
	gap: 0.65rem;
}

.filter-tabs {
	display: flex;
	gap: 0.35rem;
	flex-wrap: wrap;
}

.tab-btn {
	border: 1px solid var(--grey-300, #cbd5e1);
	background: var(--white, #fff);
	color: var(--grey-700, #334155);
	padding: 0.28rem 0.7rem;
	border-radius: 999px;
	font-size: 0.78rem;
	font-weight: 600;
	cursor: pointer;

	&.is-active {
		background: #087E75;
		border-color: #087E75;
		color: #ffffff;
	}
}

.empty-state {
	padding: 1.5rem 1rem;
	text-align: center;
	color: var(--grey-500, #64748b);
	font-size: 0.9rem;
}

.table-scroll {
	overflow-x: auto;
	border: 1px solid #e2e8f0;
	border-radius: 8px;
}

.leave-table {
	inline-size: 100%;
	border-collapse: collapse;
	font-size: 0.85rem;
	text-align: start;

	thead th {
		background: #087E75;
		color: #ffffff;
		font-weight: 700;
		padding: 0.55rem 0.7rem;
		white-space: nowrap;
	}

	tbody td {
		padding: 0.55rem 0.7rem;
		border-block-start: 1px solid #e2e8f0;
		vertical-align: top;
	}

	tbody tr:nth-child(even) {
		background: #f8fafc;
	}
}

.col-employee {
	display: flex;
	flex-direction: column;
	gap: 0.1rem;
	min-inline-size: 120px;
}

.role-hint {
	font-size: 0.72rem;
	color: #64748b;
}

.col-dates { white-space: nowrap; min-inline-size: 150px; }
.col-days { text-align: center; font-weight: 600; }
.col-reason { min-inline-size: 180px; max-inline-size: 280px; color: #334155; }
.col-note { min-inline-size: 140px; }
.col-actions { min-inline-size: 140px; }

.note-by {
	font-size: 0.76rem;
	font-weight: 600;
	color: #334155;
}

.note-text {
	font-size: 0.78rem;
	color: #64748b;
}

.muted {
	color: #94a3b8;
}

.type-pill {
	display: inline-block;
	font-size: 0.74rem;
	font-weight: 600;
	padding: 0.15rem 0.55rem;
	border-radius: 999px;
	background: #e0f2fe;
	color: #0369a1;
	white-space: nowrap;
}

.status-pill {
	display: inline-block;
	font-size: 0.74rem;
	font-weight: 700;
	padding: 0.15rem 0.55rem;
	border-radius: 999px;
	white-space: nowrap;

	&.status-pending { background: #fef3c7; color: #b45309; }
	&.status-approved { background: #dcfce7; color: #15803d; }
	&.status-rejected { background: #fee2e2; color: #b91c1c; }
}

.action-group {
	display: flex;
	gap: 0.35rem;
	flex-wrap: wrap;
}

.decision-box {
	display: flex;
	flex-direction: column;
	gap: 0.35rem;
	min-inline-size: 180px;
}

.note-input {
	padding: 0.3rem 0.5rem;
	border: 1px solid #cbd5e1;
	border-radius: 6px;
	font-size: 0.78rem;
}

.btn-approve,
.btn-reject,
.btn-delete,
.btn-cancel-sm {
	border: none;
	border-radius: 6px;
	padding: 0.28rem 0.6rem;
	font-size: 0.76rem;
	font-weight: 600;
	cursor: pointer;

	&:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}
}

.btn-approve { background: #059669; color: #ffffff; }
.btn-reject { background: #dc2626; color: #ffffff; }
.btn-delete { background: #f1f5f9; color: #475569; margin-block-start: 0.25rem; }
.btn-cancel-sm { background: #e2e8f0; color: #334155; }

.btn-report {
	background: #087E75;
	color: #ffffff;
	border: none;
	border-radius: 8px;
	padding: 0.52rem 1rem;
	font-size: 0.88rem;
	font-weight: 700;
	cursor: pointer;
	white-space: nowrap;

	&:hover {
		background: #06655E;
	}
}

.report-backdrop {
	position: fixed;
	inset: 0;
	background: rgba(15, 23, 42, 0.55);
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 1.25rem;
	z-index: 4600;
}

.report-modal {
	inline-size: min(980px, 100%);
	max-block-size: 88vh;
	background: #FFFFFF;
	border-radius: 14px;
	box-shadow: 0 24px 60px rgba(15, 23, 42, 0.25);
	display: flex;
	flex-direction: column;
	overflow: hidden;
}

.report-header {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: 1rem;
	padding: 1rem 1.25rem;
	background: #087E75;
	color: #ffffff;
}

.report-title {
	margin: 0;
	font-size: 1.15rem;
	font-weight: 700;
	color: #ffffff;
}

.report-sub {
	margin: 0.2rem 0 0;
	font-size: 0.82rem;
	color: rgba(255, 255, 255, 0.88);
}

.report-close {
	border: none;
	background: rgba(255, 255, 255, 0.16);
	color: #ffffff;
	border-radius: 6px;
	padding: 0.25rem 0.55rem;
	font-size: 0.95rem;
	font-weight: 700;
	cursor: pointer;

	&:hover {
		background: rgba(255, 255, 255, 0.28);
	}
}

.report-toolbar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	flex-wrap: wrap;
	gap: 0.75rem;
	padding: 0.85rem 1.25rem;
	border-block-end: 1px solid #E2E8F0;
	background: #F8FAFC;
}

.report-filter {
	display: flex;
	align-items: center;
	gap: 0.5rem;
	font-size: 0.85rem;
	font-weight: 600;
	color: #1E293B;
}

.btn-download {
	background: #FFFFFF;
	color: #087E75;
	border: 1px solid #087E75;
	border-radius: 8px;
	padding: 0.42rem 0.85rem;
	font-size: 0.82rem;
	font-weight: 700;
	cursor: pointer;

	&:hover:not(:disabled) {
		background: #F0FDFA;
	}

	&:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
}

.report-body {
	padding: 1rem 1.25rem 1.25rem;
	overflow-y: auto;
}

.report-highlight {
	color: #087E75;
	font-weight: 800;
}

.today-banner {
	background: #F0FDFA;
	border: 1px solid #99F6E4;
	border-inline-start: 4px solid #087E75;
	border-radius: 10px;
	padding: 0.7rem 1rem;
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: 0.6rem 0.9rem;

	&.has-people {
		background: #FFFBEB;
		border-color: #FDE68A;
		border-inline-start-color: #D97706;
	}
}

.today-label {
	display: inline-flex;
	align-items: center;
	gap: 0.4rem;
	font-size: 0.88rem;
	color: #1E293B;
	flex-shrink: 0;
}

.today-empty {
	font-size: 0.84rem;
	color: #0F766E;
}

.today-chips {
	display: flex;
	flex-wrap: wrap;
	gap: 0.45rem;
}

.today-chip {
	display: inline-flex;
	align-items: center;
	gap: 0.4rem;
	background: #FFFFFF;
	border: 1px solid #FCD34D;
	border-radius: 999px;
	padding: 0.22rem 0.65rem;
	font-size: 0.8rem;
	color: #1E293B;
}

.chip-type {
	background: #FEF3C7;
	color: #B45309;
	font-weight: 700;
	font-size: 0.7rem;
	padding: 0.08rem 0.42rem;
	border-radius: 999px;
}

.chip-role {
	font-size: 0.72rem;
	color: #64748B;
}

.kpi-card.is-quota {
	border-block-start-color: #087E75;

	&.is-quota-low {
		border-block-start-color: #dc2626;
	}
}

.kpi-sub {
	font-size: 0.72rem;
	color: #64748B;
}

.balance-hint {
	margin: 0.15rem 0 0;
	font-size: 0.82rem;
	color: #64748B;
}

.left-pill {
	display: inline-block;
	font-size: 0.74rem;
	font-weight: 700;
	padding: 0.15rem 0.55rem;
	border-radius: 999px;
	white-space: nowrap;

	&.is-full { background: #dcfce7; color: #15803d; }
	&.is-partial { background: #fef3c7; color: #b45309; }
	&.is-zero { background: #fee2e2; color: #b91c1c; }
}

.over-limit-pill {
	display: inline-block;
	font-size: 0.7rem;
	font-weight: 700;
	padding: 0.12rem 0.48rem;
	border-radius: 999px;
	background: #fef3c7;
	color: #b45309;
	border: 1px solid #fcd34d;
	white-space: nowrap;

	&.inline-gap {
		margin-inline-start: 0.3rem;
	}
}

.over-limit-warning {
	background: #FFFBEB;
	border: 1px solid #FCD34D;
	border-inline-start: 4px solid #D97706;
	color: #92400E;
	border-radius: 8px;
	padding: 0.6rem 0.85rem;
	font-size: 0.84rem;
	line-height: 1.4;
}
</style>
