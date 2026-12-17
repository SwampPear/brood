// To a whole number, and the minimum wins when the maximum is below it.
export const clamp = (value: number, min: number, max: number) => Math.round(Math.max(min, Math.min(value, max)))
