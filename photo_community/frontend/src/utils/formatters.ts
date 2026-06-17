export const formatPoints = (pointsInCents: string | number): string => {
  const cents =
    typeof pointsInCents === 'string'
      ? Number.parseInt(pointsInCents, 10)
      : pointsInCents

  if (Number.isNaN(cents)) {
    return '0.00'
  }

  return (cents / 100).toFixed(2)
}

export const formatDateTime = (value?: string): string => {
  if (!value) {
    return '-'
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }

  return date.toLocaleString()
}

export const toSafeInt = (value: string | number | undefined): number => {
  const parsed =
    typeof value === 'number' ? value : Number.parseInt(value ?? '0', 10)
  return Number.isNaN(parsed) ? 0 : parsed
}
