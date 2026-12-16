export const camId = (index: number) => `CAM-${String(index + 1).padStart(2, '0')}`

export const formatClock = (d: Date) => d.toTimeString().slice(0, 8)
