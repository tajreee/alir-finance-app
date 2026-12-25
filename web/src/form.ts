import { nextTick, reactive, ref } from 'vue'

import { ApiError } from '@/api/client'

/** Returns what is wrong with a value, or an empty text. */
export type Rule = (value: string) => string

/**
 * What every form needs: check the fields, send them once, and show what went wrong.
 *
 * A field is checked when the user leaves it, and all fields when the form is sent. While the user
 * types, an old message disappears, but no new one appears.
 *
 * If the form has several buttons, `send` gets the value of the one that was pressed.
 */
export function useForm<Field extends string>(values: Record<Field, string>, rules: Record<Field, Rule>, send: (button: string) => Promise<void>) {
  const fields = Object.keys(rules) as Field[]
  const errors = reactive<Record<string, string>>({})
  /** A problem that does not belong to one field. */
  const message = ref('')
  const busy = ref(false)

  function leave(field: Field) {
    if (values[field]) errors[field] = rules[field](values[field])
  }

  async function submit(event: Event) {
    const button = (event as SubmitEvent).submitter?.getAttribute('value') ?? ''
    if (busy.value) return
    const form = event.target as HTMLFormElement
    message.value = ''
    for (const field of fields) errors[field] = rules[field](values[field])
    if (!fields.some((field) => errors[field])) {
      busy.value = true
      try {
        await send(button)
      } catch (error) {
        show(error)
      } finally {
        busy.value = false
      }
    }
    await nextTick()
    const wrong = form.querySelector<HTMLElement>('[aria-invalid="true"]')
    ;(wrong?.querySelector('input') ?? wrong)?.focus() // a group of choices cannot have the focus itself
  }

  function show(error: unknown) {
    if (!(error instanceof ApiError)) {
      message.value = 'Something went wrong. Please try again.'
      throw error // a mistake in this app: it must be visible in the console
    }
    const known = fields.filter((field) => error.fields[field])
    for (const field of known) errors[field] = sentence(error.fields[field]!)
    if (known.length === 0) message.value = error.message
  }

  return { errors, message, busy, leave, submit }
}

/** The services write "is archived", without saying what. Below the field, "This is archived." is clear. */
const sentence = (text: string) => (/^[a-z]/.test(text) ? `This ${text}${text.endsWith('.') ? '' : '.'}` : text)

export const required =
  (message: string): Rule =>
  (value) =>
    value.trim() ? '' : message

export const email: Rule = (value) => (/^[^\s@]+@[^\s@]+$/.test(value.trim()) ? '' : 'Enter an email address, such as ana@example.com.')
