<template>
	<span class="menu-bottom-link">
		{{ $t('misc.poweredBy') }}
	</span>
</template>

<script setup lang="ts">
defineProps<{
	utmMedium?: string;
}>()
</script>

<style lang="scss">
.menu-bottom-link {
	color: var(--grey-300);
	text-align: center;
	display: block;
	padding-block-start: 1rem;
	padding-block-end: 1rem;
	font-size: .8rem;
}
</style>
