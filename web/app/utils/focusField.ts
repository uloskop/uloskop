/** Returns the cursor to a form field after an error, so nobody has to find it again. */
export const focusField = (id: string) => nextTick(() => document.getElementById(id)?.focus())
