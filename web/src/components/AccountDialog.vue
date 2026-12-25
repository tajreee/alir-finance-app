<script setup lang="ts">
import type { Account } from '@/api/ledger'
import AccountForm from '@/components/AccountForm.vue'
import ModalDialog from '@/components/ModalDialog.vue'

/** Without an account, it adds a new one. */
defineProps<{ account?: Account }>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <ModalDialog :title="account ? 'Change account' : 'Add an account'" @close="emit('close')">
    <AccountForm :account @saved="emit('close')" />
  </ModalDialog>
</template>
