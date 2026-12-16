import { useLayoutEffect, useMemo, useRef, useState } from "react";
import type { StatusSample } from "@nagare-app/dtos";

function formatBytes(bytes: number) {
  const gb = bytes / 1_000_000_000;
  if (gb >= 1) {
    return `${gb.toFixed(1)} GB`;
  }
  return `${(bytes / 1_000_000).toFixed(0)} MB`;
}

function paddedMax(value: number, steps: number[]) {
  for (const step of steps) {
    if (value <= step) return step;
  }
  const largest = steps[steps.length - 1];
  return Math.ceil(value / largest) * largest;
}

function formatPercent(value: number) {
  return `${Math.round(value)}%`;
}

function sampleTime(value: string) {
  return new Date(value).toLocaleTimeString("en-GB", {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

const CHART_HEIGHT = 220;
const PLOT_TOP = 12;
const PLOT_BOTTOM = 188;
const PLOT_HEIGHT = PLOT_BOTTOM - PLOT_TOP;
const PAD_X = 56;
const MIN_WIDTH = 320;
const MAX_POINTS = 120;

function downsample(samples: StatusSample[], maxPoints: number) {
  if (samples.length <= maxPoints) return samples;
  const picked: StatusSample[] = [];
  const step = (samples.length - 1) / (maxPoints - 1);
  for (let i = 0; i < maxPoints; i++) {
    picked.push(samples[Math.round(i * step)]);
  }
  return picked;
}

function buildPoints(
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

export default function StatusChart({ samples }: { samples: StatusSample[] }) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [containerWidth, setContainerWidth] = useState(MIN_WIDTH);

  useLayoutEffect(() => {
    const node = containerRef.current;
    if (!node) return;

    const observer = new ResizeObserver((entries) => {
      const next = entries[0]?.contentRect.width ?? MIN_WIDTH;
      setContainerWidth(Math.max(MIN_WIDTH, next));
    });
    observer.observe(node);
    return () => observer.disconnect();
  }, []);

  const visible = useMemo(
    () => downsample(samples, MAX_POINTS),
    [samples],
  );

  const width = Math.max(MIN_WIDTH, containerWidth);
  const peakCPU = visible.reduce(
    (max, sample) => Math.max(max, sample.cpu_percent),
    0,
  );
  const peakRSS = visible.reduce(
    (max, sample) => Math.max(max, sample.memory_rss_bytes),
    0,
  );
  const maxCPU = Math.max(
    100,
    paddedMax(peakCPU, [10, 25, 50, 75, 100, 150, 200, 300, 400]),
  );
  const maxRSS = paddedMax(peakRSS, [
    128 * 1_000_000,
    256 * 1_000_000,
    512 * 1_000_000,
    1 * 1_000_000_000,
    2 * 1_000_000_000,
    4 * 1_000_000_000,
    8 * 1_000_000_000,
    16 * 1_000_000_000,
  ]);

  const cpuPoints = buildPoints(visible, (s) => s.cpu_percent, maxCPU, width);
  const rssPoints = buildPoints(
    visible,
    (s) => s.memory_rss_bytes,
    maxRSS,
    width,
  );

  const last = samples[samples.length - 1];
  const firstLabel = samples[0] ? sampleTime(samples[0].timestamp) : "";
  const lastLabel = last ? sampleTime(last.timestamp) : "";

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-center justify-between">
        <h4 className="text-sm font-medium">CPU and memory</h4>
        <div className="flex items-center gap-4 text-xs text-muted-foreground">
          <span className="flex items-center gap-1.5">
            <span className="h-0.5 w-4 rounded-full bg-primary" />
            CPU {last ? `${last.cpu_percent.toFixed(1)}%` : "—"}
          </span>
          <span className="flex items-center gap-1.5">
            <span className="h-0.5 w-4 rounded-full bg-primary/35" />
            Memory {last ? formatBytes(last.memory_rss_bytes) : "—"}
          </span>
        </div>
      </div>

      {samples.length === 0 ? (
        <p className="py-10 text-center text-sm text-muted-foreground">
          Collecting samples…
        </p>
      ) : (
        <div ref={containerRef} className="mt-4 w-full pb-1">
          <svg
            width="100%"
            height={CHART_HEIGHT}
            viewBox={`0 0 ${width} ${CHART_HEIGHT}`}
            preserveAspectRatio="none"
            className="block"
            role="img"
            aria-label="Nagare Core CPU and memory over time"
          >
            {[0, 0.25, 0.5, 0.75, 1].map((ratio) => {
              const y = PLOT_BOTTOM - ratio * PLOT_HEIGHT;
              return (
                <g key={ratio}>
                  <line
                    x1={PAD_X}
                    x2={width - PAD_X}
                    y1={y}
                    y2={y}
                    stroke="currentColor"
                    strokeOpacity={0.12}
                    strokeDasharray={ratio === 0 ? undefined : "3 4"}
                    vectorEffect="non-scaling-stroke"
                  />
                  <text
                    x={PAD_X - 8}
                    y={y + 3}
                    fontSize={10}
                    fill="currentColor"
                    opacity={0.55}
                    textAnchor="end"
                  >
                    {formatPercent(maxCPU * ratio)}
                  </text>
                  <text
                    x={width - PAD_X + 8}
                    y={y + 3}
                    fontSize={10}
                    fill="currentColor"
                    opacity={0.55}
                  >
                    {formatBytes(maxRSS * ratio)}
                  </text>
                </g>
              );
            })}

            <line
              x1={PAD_X}
              x2={width - PAD_X}
              y1={PLOT_BOTTOM}
              y2={PLOT_BOTTOM}
              stroke="currentColor"
              strokeOpacity={0.3}
              vectorEffect="non-scaling-stroke"
            />

            {visible.length > 1 ? (
              <>
                <polyline
                  points={rssPoints}
                  fill="none"
                  stroke="var(--color-primary)"
                  strokeOpacity={0.35}
                  strokeWidth={2}
                  strokeLinejoin="round"
                  strokeLinecap="round"
                  vectorEffect="non-scaling-stroke"
                />
                <polyline
                  points={cpuPoints}
                  fill="none"
                  stroke="var(--color-primary)"
                  strokeWidth={2}
                  strokeLinejoin="round"
                  strokeLinecap="round"
                  vectorEffect="non-scaling-stroke"
                />
              </>
            ) : null}

            {visible.map((sample, index) => {
              const step =
                visible.length > 1
                  ? (width - PAD_X * 2) / (visible.length - 1)
                  : 0;
              const x = PAD_X + index * step;
              const cpuY =
                PLOT_BOTTOM -
                Math.min((sample.cpu_percent / maxCPU) * 100, 100) *
                  (PLOT_HEIGHT / 100);
              const rssY =
                maxRSS > 0
                  ? PLOT_BOTTOM -
                    Math.min((sample.memory_rss_bytes / maxRSS) * 100, 100) *
                      (PLOT_HEIGHT / 100)
                  : PLOT_BOTTOM;
              const label = `${sampleTime(sample.timestamp)}: CPU ${sample.cpu_percent.toFixed(1)}%, Memory ${formatBytes(sample.memory_rss_bytes)}`;

              return (
                <g key={`${sample.timestamp}-${index}`}>
                  <circle
                    cx={x}
                    cy={rssY}
                    r={2.5}
                    fill="var(--color-primary)"
                    fillOpacity={0.35}
                    vectorEffect="non-scaling-stroke"
                  >
                    <title>{label}</title>
                  </circle>
                  <circle
                    cx={x}
                    cy={cpuY}
                    r={2.5}
                    fill="var(--color-primary)"
                    vectorEffect="non-scaling-stroke"
                  >
                    <title>{label}</title>
                  </circle>
                </g>
              );
            })}

            <text
              x={PAD_X}
              y={CHART_HEIGHT - 8}
              fontSize={10}
              fill="currentColor"
              opacity={0.6}
            >
              {firstLabel}
            </text>
            <text
              x={width - PAD_X}
              y={CHART_HEIGHT - 8}
              fontSize={10}
              fill="currentColor"
              opacity={0.6}
              textAnchor="end"
            >
              {lastLabel}
            </text>
          </svg>
        </div>
      )}
    </div>
  );
}
