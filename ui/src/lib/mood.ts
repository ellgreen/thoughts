export const moods = ["Rough", "Low", "Okay", "Good", "Great"];

export const outOfFive = (average: number) => (Math.round(average * 10) / 10).toLocaleString(undefined, { maximumFractionDigits: 1 });
