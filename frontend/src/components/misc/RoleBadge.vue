<template>
	<span
		v-if="isElevated || showStaff"
		class="role-badge"
		:class="badgeClass"
	>
		{{ label }}
	</span>
</template>

<script setup lang="ts">
import {computed} from 'vue'

const props = withDefaults(defineProps<{
	role?: string | null,
	showStaff?: boolean,
}>(), {
	role: 'staff',
	showStaff: false,
})

const isAdmin = computed(() => props.role === 'admin')
const isManager = computed(() => props.role === 'manager')
const isElevated = computed(() => isAdmin.value || isManager.value)

const badgeClass = computed(() => {
	if (isAdmin.value) return 'is-admin'
	if (isManager.value) return 'is-manager'
	return 'is-staff'
})

const label = computed(() => {
	if (isAdmin.value) return 'Owner / Admin'
	if (isManager.value) return 'Manager'
	return 'Employee'
})
</script>

<style lang="scss" scoped>
.role-badge {
	display: inline-flex;
	align-items: center;
	padding: 0.12rem 0.5rem;
	border-radius: 999px;
	font-size: 0.7rem;
	font-weight: 700;
	letter-spacing: 0.02em;
	line-height: 1.3;
	white-space: nowrap;
	vertical-align: middle;

	&.is-admin {
		background: #fef3c7;
		color: #92400e;
		border: 1px solid #fcd34d;
	}

	&.is-manager {
		background: #ede9fe;
		color: #5b21b6;
		border: 1px solid #c4b5fd;
	}

	&.is-staff {
		background: var(--grey-100);
		color: var(--grey-600);
		border: 1px solid var(--grey-200);
	}
}
</style>
