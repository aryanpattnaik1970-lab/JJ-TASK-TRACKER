<template>
	<div class="excel-import-page">
		<div class="page-header">
			<h1 class="import-title">
				Excel / CSV Import
			</h1>
			<p class="import-subtitle">
				Upload your Excel (<code>.xlsx</code>) or <code>.csv</code> tracker sheet.
				Before importing, a <strong>Review &amp; Merge Projects</strong> dialog opens so you can rename or merge duplicate projects and prevent repeating names.
			</p>
		</div>

		<Message
			v-if="!authStore.isManagerOrAdmin"
			variant="danger"
		>
			Only Owner / Admin and Managers can import Excel or CSV files.
		</Message>

		<template v-else>
			<Message
				v-if="errorMessage"
				variant="danger"
				class="mbe-4"
			>
				{{ errorMessage }}
			</Message>

			<Message
				v-if="importResult"
				variant="success"
				class="mbe-4"
			>
				<div class="result-box">
					<strong>Import complete!</strong>
					Created <strong>{{ importResult.imported_tasks }}</strong> new task{{ importResult.imported_tasks === 1 ? '' : 's' }}
					<template v-if="importResult.updated_tasks > 0">
						and updated <strong>{{ importResult.updated_tasks }}</strong> existing task{{ importResult.updated_tasks === 1 ? '' : 's' }} (remarks, owners &amp; status)
					</template>
					({{ importResult.reused_projects }} existing project{{ importResult.reused_projects === 1 ? '' : 's' }} reused,
					{{ importResult.created_projects }} new project{{ importResult.created_projects === 1 ? '' : 's' }} created).
					<RouterLink
						:to="{name: 'home'}"
						class="go-dashboard-link"
					>
						View Dashboard &amp; Table →
					</RouterLink>
				</div>
			</Message>

			<Card class="upload-card">
				<div class="expected-cols">
					<span class="cols-label">Supported Columns:</span>
					<span class="col-chip">SL#</span>
					<span class="col-chip">Project</span>
					<span class="col-chip">Task</span>
					<span class="col-chip">Owner</span>
					<span class="col-chip">Status</span>
					<span class="col-chip">Priority</span>
					<span class="col-chip">Remark</span>
				</div>

				<label class="dropzone">
					<input
						ref="fileInput"
						type="file"
						accept=".xlsx,.csv"
						class="hidden-file"
						:disabled="previewLoading"
						@change="onFileSelected"
					>
					<span class="dropzone-icon">📊</span>
					<span class="dropzone-title">
						{{ previewLoading ? 'Reading spreadsheet…' : 'Click to choose your Excel (.xlsx) or CSV (.csv) file' }}
					</span>
					<span class="dropzone-hint">
						A review dialog will open first — nothing is imported until you confirm.
					</span>
				</label>
			</Card>

			<!-- EDIT & MERGE PROJECTS DIALOGUE BOX -->
			<div
				v-if="dialogOpen && preview"
				class="dialog-backdrop"
				@click.self="closeDialog"
			>
				<div
					class="merge-dialog"
					role="dialog"
					aria-modal="true"
					aria-labelledby="merge-dialog-title"
				>
					<div class="dialog-header">
						<div>
							<h2
								id="merge-dialog-title"
								class="dialog-title"
							>
								Review &amp; Merge Projects before Import
							</h2>
							<p class="dialog-subtitle">
								File: <strong>{{ preview.file_name }}</strong> · {{ editableRows.length }} tasks detected ·
								{{ uniqueFinalProjectCount }} final project{{ uniqueFinalProjectCount === 1 ? '' : 's' }}
							</p>
						</div>
						<button
							type="button"
							class="btn-close"
							aria-label="Close"
							@click="closeDialog"
						>
							✕
						</button>
					</div>

					<div class="dialog-body">
						<section class="merge-section">
							<h3 class="section-title">
								1. Edit or Merge Project Names
							</h3>
							<p class="section-hint">
								Rename any project or choose an existing/other project to merge it into. Duplicate names are automatically combined!
							</p>
							<table class="merge-table">
								<thead>
									<tr>
										<th>Found in Excel</th>
										<th>Tasks</th>
										<th>Final Project Name (Editable)</th>
										<th>Quick Merge Into</th>
									</tr>
								</thead>
								<tbody>
									<tr
										v-for="grp in preview.project_groups"
										:key="grp.source_name"
									>
										<td class="src-name">
											{{ grp.source_name }}
											<span
												v-if="grp.matches_existing"
												class="match-tag"
											>Matched</span>
										</td>
										<td class="count-cell">
											{{ grp.count }}
										</td>
										<td>
											<input
												v-model="projectMap[grp.source_name]"
												type="text"
												class="inline-input"
												placeholder="Final project name"
											>
										</td>
										<td>
											<select
												class="inline-select"
												:value="projectMap[grp.source_name]"
												@change="projectMap[grp.source_name] = ($event.target as HTMLSelectElement).value"
											>
												<optgroup
													v-if="(preview.existing_projects?.length ?? 0) > 0"
													label="Existing Projects"
												>
													<option
														v-for="ex in preview.existing_projects"
														:key="`ex-${ex}`"
														:value="ex"
													>
														{{ ex }}
													</option>
												</optgroup>
												<optgroup label="From This File">
													<option
														v-for="opt in fileTargetOptions"
														:key="`fn-${opt}`"
														:value="opt"
													>
														{{ opt }}
													</option>
												</optgroup>
											</select>
										</td>
									</tr>
								</tbody>
							</table>
						</section>

						<section class="preview-section">
							<h3 class="section-title">
								2. Preview &amp; Edit Tasks ({{ editableRows.length }})
							</h3>
							<div class="preview-scroll">
								<table class="preview-table">
									<thead>
										<tr>
											<th>SL#</th>
											<th>Final Project</th>
											<th>Task</th>
											<th>Owner</th>
											<th>Status</th>
											<th>Priority</th>
											<th>Remark</th>
										</tr>
									</thead>
									<tbody>
										<tr
											v-for="(row, idx) in editableRows.slice(0, 100)"
											:key="idx"
										>
											<td class="sl-cell">
												{{ row.sl }}
											</td>
											<td class="final-proj-cell">
												{{ projectMap[row.project] || row.project }}
											</td>
											<td>
												<input
													v-model="row.task"
													type="text"
													class="inline-input is-compact"
												>
											</td>
											<td>
												<input
													v-model="row.owner"
													type="text"
													class="inline-input is-compact"
												>
											</td>
											<td>
												<input
													v-model="row.status"
													type="text"
													class="inline-input is-compact"
												>
											</td>
											<td>
												<input
													v-model="row.priority"
													type="text"
													class="inline-input is-compact"
												>
											</td>
											<td>
												<input
													v-model="row.remark"
													type="text"
													class="inline-input is-compact"
												>
											</td>
										</tr>
									</tbody>
								</table>
								<p
									v-if="editableRows.length > 100"
									class="truncated-note"
								>
									Showing first 100 rows in preview — all {{ editableRows.length }} rows will be imported.
								</p>
							</div>
						</section>
					</div>

					<div class="dialog-footer">
						<button
							type="button"
							class="btn-cancel"
							:disabled="importing"
							@click="closeDialog"
						>
							Cancel
						</button>
						<button
							type="button"
							class="btn-confirm"
							:disabled="importing || editableRows.length === 0"
							@click="confirmImport"
						>
							{{ importing ? 'Importing…' : `Confirm & Import ${editableRows.length} Tasks` }}
						</button>
					</div>
				</div>
			</div>
		</template>
	</div>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import Card from '@/components/misc/Card.vue'
import Message from '@/components/misc/Message.vue'
import {useAuthStore} from '@/stores/auth'
import {useTitle} from '@/composables/useTitle'
import {getToken} from '@/helpers/auth'
import {success} from '@/message'

type ExcelRow = {
	sl: string,
	project: string,
	task: string,
	owner: string,
	status: string,
	priority: string,
	remark: string,
}
type ProjectGroup = {
	source_name: string,
	count: number,
	suggested_target: string,
	matches_existing: boolean,
}
type PreviewResponse = {
	file_name: string,
	total_rows: number,
	existing_projects: string[],
	project_groups: ProjectGroup[],
	rows: ExcelRow[],
}
type ConfirmResponse = {
	imported_tasks: number,
	updated_tasks: number,
	created_projects: number,
	reused_projects: number,
	skipped_rows: number,
	projects: string[],
}

useTitle('Excel / CSV Import')

const authStore = useAuthStore()
const fileInput = ref<HTMLInputElement | null>(null)
const previewLoading = ref(false)
const importing = ref(false)
const errorMessage = ref('')
const dialogOpen = ref(false)
const preview = ref<PreviewResponse | null>(null)
const projectMap = ref<Record<string, string>>({})
const editableRows = ref<ExcelRow[]>([])
const importResult = ref<ConfirmResponse | null>(null)

function apiUrl(path: string) {
	const base = (window.API_URL || '').replace(/\/+$/, '')
	return `${base}${path}`
}

const fileTargetOptions = computed(() => {
	const set = new Set<string>()
	Object.values(projectMap.value).forEach(v => {
		const trimmed = v.trim()
		if (trimmed) set.add(trimmed)
	})
	return Array.from(set).sort((a, b) => a.localeCompare(b))
})

const uniqueFinalProjectCount = computed(() => {
	const set = new Set<string>()
	Object.values(projectMap.value).forEach(v => {
		const key = v.trim().toLowerCase().replace(/\s+/g, '')
		if (key) set.add(key)
	})
	return set.size
})

async function onFileSelected(event: Event) {
	const input = event.target as HTMLInputElement
	const file = input.files?.[0]
	if (!file) return

	previewLoading.value = true
	errorMessage.value = ''
	importResult.value = null

	try {
		const formData = new FormData()
		formData.append('file', file)
		const res = await fetch(apiUrl('/api/v2/excel-import/preview'), {
			method: 'POST',
			headers: {Authorization: `Bearer ${getToken()}`},
			body: formData,
		})
		const body = await res.json().catch(() => ({}))
		if (!res.ok) {
			throw new Error(body.detail || body.title || `Could not read file (HTTP ${res.status}).`)
		}
		preview.value = body
		const map: Record<string, string> = {}
		for (const grp of body.project_groups as ProjectGroup[]) {
			map[grp.source_name] = grp.suggested_target || grp.source_name
		}
		projectMap.value = map
		editableRows.value = (body.rows as ExcelRow[]).map(r => ({...r}))
		dialogOpen.value = true
	} catch (e) {
		errorMessage.value = e instanceof Error ? e.message : 'Could not parse spreadsheet.'
	} finally {
		previewLoading.value = false
		if (fileInput.value) fileInput.value.value = ''
	}
}

function closeDialog() {
	if (importing.value) return
	dialogOpen.value = false
}

async function confirmImport() {
	if (!preview.value) return
	importing.value = true
	errorMessage.value = ''
	try {
		const res = await fetch(apiUrl('/api/v2/excel-import/confirm'), {
			method: 'POST',
			headers: {
				Authorization: `Bearer ${getToken()}`,
				'Content-Type': 'application/json',
			},
			body: JSON.stringify({
				rows: editableRows.value,
				project_map: projectMap.value,
			}),
		})
		const body = await res.json().catch(() => ({}))
		if (!res.ok) {
			throw new Error(body.detail || body.title || `Import failed (HTTP ${res.status}).`)
		}
		importResult.value = body
		dialogOpen.value = false
		preview.value = null
		const msg = body.updated_tasks > 0
			? `Created ${body.imported_tasks} new tasks and updated ${body.updated_tasks} existing tasks!`
			: `Imported ${body.imported_tasks} tasks cleanly!`
		success({message: msg})
	} catch (e) {
		errorMessage.value = e instanceof Error ? e.message : 'Import failed.'
	} finally {
		importing.value = false
	}
}
</script>

<style scoped lang="scss">
.excel-import-page {
	max-inline-size: 920px;
	margin-inline: auto;
	padding-block-end: 2rem;
}

.page-header {
	margin-block-end: 1.25rem;
}

.import-title {
	font-size: 1.75rem;
	font-weight: 700;
	line-height: 1.25;
	margin: 0 0 0.45rem;
	color: var(--grey-900, #0f172a);
}

.import-subtitle {
	color: var(--grey-500, #64748b);
	font-size: 0.94rem;
	line-height: 1.5;
	margin: 0;
}

.result-box {
	display: flex;
	align-items: center;
	gap: 0.6rem;
	flex-wrap: wrap;
}

.go-dashboard-link {
	font-weight: 700;
	text-decoration: underline;
	color: inherit;
	margin-inline-start: auto;
}

.upload-card {
	padding: 1.25rem;
}

.expected-cols {
	display: flex;
	align-items: center;
	gap: 0.45rem;
	flex-wrap: wrap;
	margin-block-end: 1rem;
}

.cols-label {
	font-size: 0.82rem;
	font-weight: 700;
	color: var(--grey-600);
}

.col-chip {
	background: #ecfdf5;
	color: #166534;
	border: 1px solid #86efac;
	border-radius: 6px;
	padding: 0.16rem 0.5rem;
	font-size: 0.78rem;
	font-weight: 700;
}

.dropzone {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	gap: 0.45rem;
	padding: 2.5rem 1.5rem;
	border: 2px dashed #087E75;
	border-radius: 12px;
	background: #F0FDFA;
	cursor: pointer;
	text-align: center;
	transition: background-color 0.15s ease;

	&:hover {
		background: #CCFBF1;
	}
}

.hidden-file {
	display: none;
}

.dropzone-icon {
	font-size: 2rem;
}

.dropzone-title {
	font-size: 1rem;
	font-weight: 700;
	color: #087E75;
}

.dropzone-hint {
	font-size: 0.84rem;
	color: #0F766E;
}

.dialog-backdrop {
	position: fixed;
	inset: 0;
	background: rgba(15, 23, 42, 0.55);
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 1.25rem;
	z-index: 4500;
}

.merge-dialog {
	inline-size: min(1120px, 100%);
	max-block-size: 90vh;
	background: var(--white, #fff);
	border-radius: 14px;
	box-shadow: 0 24px 60px rgba(0, 0, 0, 0.25);
	display: flex;
	flex-direction: column;
	overflow: hidden;
}

.dialog-header {
	display: flex;
	align-items: flex-start;
	justify-content: space-between;
	gap: 1rem;
	padding: 1rem 1.25rem;
	background: #087E75;
	color: #ffffff;
}

.dialog-title {
	font-size: 1.15rem;
	font-weight: 700;
	margin: 0;
	color: #ffffff;
}

.dialog-subtitle {
	font-size: 0.82rem;
	color: rgba(255, 255, 255, 0.85);
	margin: 0.2rem 0 0;
}

.btn-close {
	border: none;
	background: rgba(255, 255, 255, 0.16);
	color: #ffffff;
	inline-size: 32px;
	block-size: 32px;
	border-radius: 8px;
	cursor: pointer;
	font-size: 1rem;
}

.dialog-body {
	padding: 1rem 1.25rem;
	overflow-y: auto;
	display: flex;
	flex-direction: column;
	gap: 1.25rem;
}

.section-title {
	font-size: 0.98rem;
	font-weight: 700;
	margin: 0 0 0.25rem;
}

.section-hint {
	font-size: 0.82rem;
	color: var(--grey-500);
	margin: 0 0 0.65rem;
}

.merge-table,
.preview-table {
	inline-size: 100%;
	border-collapse: collapse;
	font-size: 0.82rem;

	th {
		background: #f1f5f9;
		color: #0f172a;
		font-weight: 700;
		text-align: start;
		padding: 0.45rem 0.55rem;
		border: 1px solid #cbd5e1;
		white-space: nowrap;
	}

	td {
		padding: 0.35rem 0.5rem;
		border: 1px solid #e2e8f0;
		vertical-align: middle;
	}
}

.src-name {
	font-weight: 600;
}

.match-tag {
	margin-inline-start: 0.4rem;
	font-size: 0.68rem;
	font-weight: 700;
	padding: 0.1rem 0.4rem;
	border-radius: 999px;
	background: #dcfce7;
	color: #166534;
}

.count-cell,
.sl-cell {
	text-align: center;
	color: var(--grey-600);
}

.final-proj-cell {
	font-weight: 600;
	white-space: nowrap;
}

.inline-input,
.inline-select {
	inline-size: 100%;
	min-inline-size: 120px;
	padding: 0.28rem 0.45rem;
	border-radius: 6px;
	border: 1px solid #cbd5e1;
	font-size: 0.82rem;
	background: #ffffff;

	&.is-compact {
		min-inline-size: 90px;
	}
}

.preview-scroll {
	max-block-size: 280px;
	overflow: auto;
	border: 1px solid #cbd5e1;
	border-radius: 8px;
}

.truncated-note {
	font-size: 0.78rem;
	color: var(--grey-500);
	padding: 0.4rem 0.6rem;
	margin: 0;
}

.dialog-footer {
	display: flex;
	align-items: center;
	justify-content: flex-end;
	gap: 0.6rem;
	padding: 0.85rem 1.25rem;
	border-block-start: 1px solid #e2e8f0;
	background: #f8fafc;
}

.btn-cancel,
.btn-confirm {
	border: none;
	border-radius: 8px;
	padding: 0.48rem 1rem;
	font-size: 0.88rem;
	font-weight: 700;
	cursor: pointer;

	&:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}
}

.btn-cancel {
	background: #e2e8f0;
	color: #334155;
}

.btn-confirm {
	background: #087E75;
	color: #ffffff;

	&:hover:not(:disabled) {
		background: #06655E;
	}
}
</style>
