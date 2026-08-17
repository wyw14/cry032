import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

export const usePlanStore = defineStore('dispatch-plan', () => {
  const selectedId = ref('')
  const selectedVersion = ref(0)
  const draftState = ref<'draft' | 'confirmed' | 'executing'>('draft')
  const isDraft = computed(() => draftState.value === 'draft')

  function select(planId: string, version: number, state: typeof draftState.value = 'draft') {
    selectedId.value = planId
    selectedVersion.value = version
    draftState.value = state
  }

  function advance(version: number, state: typeof draftState.value) {
    if (version < selectedVersion.value) return false
    selectedVersion.value = version
    draftState.value = state
    return true
  }

  return { selectedId, selectedVersion, draftState, isDraft, select, advance }
})
