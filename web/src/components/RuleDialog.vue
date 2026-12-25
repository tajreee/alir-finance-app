<script setup lang="ts">
import { Calendar, Pencil, Repeat } from '@lucide/vue'
import { computed, ref } from 'vue'

import { ApiError } from '@/api/client'
import { createRule, deleteRule, pauseRule, type RecurringRule, replaceRule, type RuleDetails } from '@/api/ledger'
import BaseButton from '@/components/BaseButton.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import EntryFields from '@/components/EntryFields.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import { isDate, today } from '@/dates'
import { useEntry } from '@/entry-form'
import { useForm } from '@/form'
import { FREQUENCIES, rhythm } from '@/rules'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

/** Without a rule, it adds a new one. */
const props = defineProps<{ rule?: RecurringRule }>()
const emit = defineEmits<{ close: [] }>()

const ledger = useLedger()
const old = props.rule
const now = today(useSession().user!.timezone)
/** The ledger stopped it, for example because an account was archived. */
const stopped = Boolean(old?.paused && old.pausedReason)

const form = useEntry(old, { frequency: old?.frequency ?? 'MONTHLY', startDate: old?.startDate ?? now, endDate: old?.endDate ?? '' })
const values = form.values
const saved = JSON.stringify(values)
const timing = computed(() => ({ frequency: values.frequency as RecurringRule['frequency'], startDate: values.startDate }))
const text = computed(() => (isDate(values.startDate) ? rhythm(timing.value) : null))

const { errors, message, busy, submit } = useForm(
  values,
  {
    ...form.rules,
    frequency: () => '',
    startDate: (date) => (!isDate(date) ? 'Choose a date.' : date < now && date !== old?.startDate ? 'Choose today or a later date.' : ''),
    endDate: (date) => (date && date < values.startDate ? 'Choose a date after the first one.' : ''),
  },
  async (button) => {
    if (old && button === 'pause') await pauseRule(old.id, !old.paused)
    else {
      const details: RuleDetails = { ...form.details(), ...timing.value, endDate: values.endDate || null }
      try {
        await (old ? replaceRule(old.id, details) : createRule(details))
      } catch (error) {
        if (old || !(error instanceof ApiError) || error.status !== 0) throw error
        void ledger.changed()
        throw new ApiError(0, 'The server did not answer. Look at your rules before you try again: it may have been added.')
      }
      if (stopped) await pauseRule(old!.id, false)
    }
    finish()
  },
)
function finish() {
  void ledger.changed()
  emit('close')
}

const asking = ref<'' | 'discard' | 'delete'>('')
function close(forced: boolean) {
  if (!forced && JSON.stringify(values) !== saved) asking.value = 'discard'
  else emit('close')
}

const problem = ref('')
async function remove() {
  problem.value = ''
  try {
    await deleteRule(old!.id)
  } catch (error) {
    if (!(error instanceof ApiError)) throw error
    if (error.status !== 404) {
      problem.value = error.message
      return
    }
  }
  finish()
}
</script>

<template>
  <ModalDialog side :title="old ? 'Change rule' : 'New rule'" @close="close">
    <form novalidate @submit.prevent="submit">
      <EntryFields :form :errors :text />
      <FormField v-model="values.frequency" label="Repeat" name="frequency" type="select" :icon="Repeat">
        <option v-for="(label, value) in FREQUENCIES" :key="value" :value>{{ label }}</option>
      </FormField>
      <div class="two">
        <FormField v-model="values.startDate" label="First date" name="startDate" type="date" :min="old ? undefined : now" max="2100-12-31" :icon="Calendar" :error="errors.startDate" @input="errors.startDate = ''" />
        <FormField v-model="values.endDate" label="Last date" name="endDate" type="date" placeholder="No end" :min="values.startDate" max="2100-12-31" :icon="Calendar" :error="errors.endDate" @input="errors.endDate = ''" />
      </div>
      <FormField v-model="values.description" label="Description" name="description" placeholder="Optional, for example Rent" maxlength="500" autocomplete="off" :icon="Pencil" :error="errors.description" @input="errors.description = ''" />

      <div class="end">
        <p v-if="old">What it has already recorded stays as it is.</p>
        <ErrorMessage :message />
        <div class="buttons">
          <BaseButton type="submit" value="save" :busy>{{ busy ? 'Saving…' : stopped ? 'Save and continue' : old ? 'Save changes' : 'Save rule' }}</BaseButton>
          <BaseButton v-if="old && !stopped" kind="secondary" type="submit" value="pause" :busy>{{ old.paused ? 'Continue' : 'Pause' }}</BaseButton>
          <BaseButton v-if="old" kind="secondary" class="delete" @click="asking = 'delete'">Delete</BaseButton>
        </div>
      </div>
    </form>
    <ConfirmDialog v-if="asking === 'discard'" title="Close without saving?" text="What you entered will be lost." yes="Close without saving" no="Keep editing" @no="asking = ''" @yes="emit('close')" />
    <ConfirmDialog v-if="asking === 'delete'" title="Delete this rule?" text="Nothing more will be recorded. What it has already recorded stays." yes="Delete" no="Keep it" :problem @no="asking = ''" @yes="remove" />
  </ModalDialog>
</template>

<style scoped>
form {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 12px;
}
.two {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.end {
  display: grid;
  gap: 12px;
  margin-top: auto;
  padding-top: 8px;
}
.end p {
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.buttons > * {
  min-height: 48px;
}
.buttons > :first-child {
  flex: 1;
}
.delete {
  color: var(--bad);
}
@media (width < 480px) {
  .two {
    grid-template-columns: 1fr;
  }
}
</style>
