<script lang="ts" setup>
import {computed} from 'vue'
import {useAuthStore} from '@/stores/auth'
import {useBaseStore} from '@/stores/base'
import {useTasks} from '@/composables/useTasks'
const authStore = useAuthStore()
const baseStore = useBaseStore()
const query = useTasks({params: {per_page: 1}}, {enabled: () => authStore.isManagerOrAdmin && !baseStore.hasTasks})
const loading = query.isFetching
const show = computed(() => authStore.isManagerOrAdmin
	&& !baseStore.hasTasks
	&& query.isSuccess.value
	&& query.tasks.value.length === 0)
</script>

<template>
	<template v-if="show && !loading">
		<p class="mbs-4">
			Upload your Excel (<code>.xlsx</code>) or <code>.csv</code> sheet with automatic Owner assignment, Remarks, and project merging:
		</p>
		<XButton
			:to="{ name: 'excel.import' }"
			:shadow="false"
		>
			Excel / CSV Import
		</XButton>
	</template>
</template>
