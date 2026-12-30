<template>
	<button
		v-if="task.comment_count && task.comment_count > 0"
		v-tooltip="tooltip"
		type="button"
		class="comment-count"
		:class="{'is-unread': task.is_unread, 'is-expanded': expanded}"
		:aria-expanded="expanded ? 'true' : 'false'"
		:aria-label="tooltip"
		@click.prevent.stop="emit('toggle')"
	>
		<Icon :icon="['far', 'comments']" />
		<span class="comment-count-badge">{{ task.comment_count }}</span>
		<span
			v-if="task.is_unread"
			class="unread-indicator"
		/>
	</button>
</template>

<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'

import type {Task as ITask} from '@/client/generated'

const props = defineProps<{
	task: ITask,
	expanded?: boolean,
}>()

const emit = defineEmits<{
	toggle: [],
}>()

const {t} = useI18n({useScope: 'global'})

const tooltip = computed(() => props.expanded
	? 'Hide comments'
	: `${t('task.attributes.comment', props.task.comment_count ?? 0)} — click to view`)
</script>

<style scoped lang="scss">
.comment-count {
	display: inline-flex;
	align-items: center;
	gap: 0.25rem;
	font-size: 0.875rem;
	color: var(--text-muted);
	background: transparent;
	border: none;
	border-radius: 6px;
	padding: 0.1rem 0.35rem;
	cursor: pointer;
	transition: background-color 0.15s ease, color 0.15s ease;

	.comment-count-badge {
		font-weight: 600;
		font-size: 0.75rem;
		line-height: 1;
	}

	&:hover,
	&.is-expanded {
		color: var(--primary);
		background: rgba(25, 115, 255, 0.1);
	}

	&.is-unread {
		font-weight: 600;
		color: var(--primary);

		.unread-indicator {
			display: inline-block;
			inline-size: 0.375rem;
			block-size: 0.375rem;
			background-color: var(--primary);
			border-radius: 50%;
			margin-inline-start: 0.125rem;
			animation: pulse 2s infinite;
		}
	}
}
</style>

