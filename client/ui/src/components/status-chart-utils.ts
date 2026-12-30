import type { StatusSample } from "@nagare-app/dtos";

export const CHART_HEIGHT = 220;
export const PLOT_TOP = 12;
export const PLOT_BOTTOM = 188;
export const PLOT_HEIGHT = PLOT_BOTTOM - PLOT_TOP;
export const PAD_X = 56;
export const MIN_WIDTH = 320;
const MAX_POINTS = 120;

export function paddedMax(value: number, steps: number[]) {
  for (const step of steps) {
    if (value <= step) return step;
  }
  const largest = steps[steps.length - 1];
  return Math.ceil(value / largest) * largest;
}

export function formatPercent(value: number) {
  return `${Math.round(value)}%`;
}

export function sampleTime(value: string) {
  return new Date(value).toLocaleTimeString("en-GB", {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

export function downsample(samples: StatusSample[], maxPoints = MAX_POINTS) {
  if (samples.length <= maxPoints) return samples;
  const picked: StatusSample[] = [];
  const step = (samples.length - 1) / (maxPoints - 1);
  for (let i = 0; i < maxPoints; i++) {
    picked.push(samples[Math.round(i * step)]);
  }
  return picked;
}

export function buildPoints(
  samples: StatusSample[],
  accessor: (sample: StatusSample) => number,
  max: number,
  width: number,
) {
  if (samples.length === 0 || max <= 0) return "";
  const step =
    samples.length > 1 ? (width - PAD_X * 2) / (samples.length - 1) : 0;

  return samples
    .map((sample, index) => {
      const x = PAD_X + index * step;
      const y =
        PLOT_BOTTOM -
        Math.min((accessor(sample) / max) * 100, 100) * (PLOT_HEIGHT / 100);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(" ");
}
