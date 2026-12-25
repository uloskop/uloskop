<script setup lang="ts">
import uPlot from 'uplot'
import { buttonVariants } from '~/components/ui/button'
import type { ScaleEvent } from '~/types/api'
import {
  formatChartAxisTick,
  formatDeltaKg,
  formatNumber,
  formatShortDateTime,
} from '~/utils/format'

const { t } = useLang()

export interface ChartSeriesSpec {
  label: string
  values: (number | null)[]
  color: string
  width?: number
  dash?: number[]
  unit: string
  decimals?: 1 | 2
  bars?: boolean // columns from zero instead of a line
}

const props = withDefaults(defineProps<{
  timestamps: number[]
  series: ChartSeriesSpec[]
  events?: ScaleEvent[]
  height?: number
  compact?: boolean
  ariaLabel?: string
  // Selected period: the x axis then spans the whole period even when data covers less of it.
  rangeDays?: number
}>(), {
  events: () => [],
  height: 280,
  compact: false,
})

const containerRef = ref<HTMLElement | null>(null)
let plot: uPlot | null = null
let resizeObserver: ResizeObserver | null = null

const hasData = computed(() => {
  if (props.timestamps.length === 0) return false
  return props.series.some(s => s.values.some(v => v !== null && v !== undefined && Number.isFinite(v)))
})

// What the picture shows, in words for screen readers.
const summary = computed(() => [
  ...props.series.flatMap((s) => {
    const values = s.values.filter(v => v != null)
    if (!values.length) return []
    const text = (v: number) => `${formatNumber(v, s.decimals ?? 2)} ${s.unit}`
    let min = values[0]!
    let max = min
    for (const v of values) {
      if (v < min) min = v
      if (v > max) max = v
    }
    return t(`${s.label}: nejméně ${text(min)}, nejvíce ${text(max)}, naposledy ${text(values.at(-1)!)}.`, `${s.label}: lowest ${text(min)}, highest ${text(max)}, latest ${text(values.at(-1)!)}.`)
  }),
  ...props.events.map(ev => `${formatShortDateTime(ev.ts)}: ${ev.label || formatDeltaKg(ev.delta, 1)}.`),
].join(' '))

function destroyPlot() {
  if (plot) {
    plot.destroy()
    plot = null
  }
}

function buildPlot() {
  destroyPlot()
  const el = containerRef.value
  if (!el || !hasData.value) return

  const width = Math.max(240, Math.floor(el.clientWidth || 320))
  const firstTs = props.timestamps[0] ?? 0
  const lastTs = props.timestamps[props.timestamps.length - 1] ?? firstTs
  const endTs = props.rangeDays ? Math.max(lastTs, Math.floor(Date.now() / 1000)) : lastTs
  const spanSec = props.rangeDays ? props.rangeDays * 86400 : Math.max(0, lastTs - firstTs)

  // Index of the newest point that has a value, shown in the legend while nobody hovers.
  let latestIdx = -1
  for (let i = props.timestamps.length - 1; i >= 0 && latestIdx < 0; i--) {
    if (props.series.some(s => s.values[i] != null)) latestIdx = i
  }
  function showLatest(u: uPlot) {
    if (latestIdx >= 0 && u.cursor.idx == null) u.setLegend({ idx: latestIdx })
  }

  const unit = props.series[0]?.unit ?? ''

  // uPlot mounts the label inside its clickable header. A native button also
  // passes Enter and Space through to the same series toggle.
  function legendLabel(label: string) {
    if (props.compact) return label
    const button = document.createElement('button')
    button.type = 'button'
    button.className = buttonVariants({ variant: 'ghost' })
    button.textContent = label
    button.setAttribute('aria-pressed', 'true')
    return button
  }

  const uSeries: uPlot.Series[] = [
    {
      label: t('Čas', 'Time'),
      value: (_u, v) => (v == null ? '–' : formatShortDateTime(v)),
    },
    ...props.series.map((s): uPlot.Series => ({
      label: legendLabel(s.label),
      stroke: s.color,
      width: s.bars ? 0 : s.width ?? 2,
      fill: s.bars ? s.color : undefined,
      paths: s.bars ? uPlot.paths.bars!({ size: [0.75, 40], align: 1 }) : undefined,
      dash: s.dash,
      spanGaps: false,
      points: { show: false },
      value: (_u, v) => (v == null ? '–' : `${formatNumber(v, s.decimals ?? 2)} ${s.unit}`),
    })),
  ]

  const events = props.events ?? []

  const drawEventsPlugin: uPlot.Plugin = {
    hooks: {
      draw: [
        (u: uPlot) => {
          if (events.length === 0) return
          const ctx = u.ctx
          const { top, height } = u.bbox
          const dpr = window.devicePixelRatio || 1

          ctx.save()
          for (const ev of events) {
            const x = Math.round(u.valToPos(ev.ts, 'x', true))
            if (x < u.bbox.left || x > u.bbox.left + u.bbox.width) continue

            const isSwarm = ev.kind === 'roj?'
            ctx.strokeStyle = isSwarm ? chartColors.red : chartColors.green
            ctx.lineWidth = 1.5 * dpr
            ctx.setLineDash([4 * dpr, 4 * dpr])
            ctx.beginPath()
            ctx.moveTo(x, top)
            ctx.lineTo(x, top + height)
            ctx.stroke()
            ctx.setLineDash([])

            if (!props.compact) {
              const tag = ev.label || formatDeltaKg(ev.delta, 1)
              ctx.font = `700 ${Math.round(12 * dpr)}px "Atkinson Hyperlegible", sans-serif`
              const textW = ctx.measureText(tag).width
              const padX = 5 * dpr
              const boxW = textW + padX * 2
              const boxH = 18 * dpr
              let bx = x + 4 * dpr
              if (bx + boxW > u.bbox.left + u.bbox.width) {
                bx = x - boxW - 4 * dpr
              }
              bx = Math.max(u.bbox.left, bx)
              const by = top + 4 * dpr
              ctx.fillStyle = chartColors.label
              ctx.strokeStyle = isSwarm ? chartColors.red : chartColors.green
              ctx.lineWidth = 1 * dpr
              ctx.fillRect(bx, by, boxW, boxH)
              ctx.strokeRect(bx, by, boxW, boxH)
              ctx.fillStyle = chartColors.text
              ctx.textBaseline = 'middle'
              ctx.textAlign = 'left'
              ctx.fillText(tag, bx + padX, by + boxH / 2)
            }
          }
          ctx.restore()
        },
      ],
    },
  }

  const opts: uPlot.Options = {
    width,
    height: props.height,
    padding: props.compact ? [8, 8, 0, 0] : [12, 12, 0, 0],
    cursor: {
      drag: { x: false, y: false },
    },
    legend: {
      show: !props.compact,
      markers: { dash: (_u, i) => props.series[i - 1]?.dash ? 'dashed' : 'solid' },
    },
    scales: {
      ...(props.rangeDays && { x: { time: true, range: () => [endTs - spanSec, endTs] as [number, number] } }),
      ...(props.series[0]?.bars && { y: { range: (_u: uPlot, _min: number, max: number) => [0, Math.max(1, max * 1.1)] as [number, number] } }),
    },
    hooks: {
      ready: [showLatest],
      setCursor: [showLatest],
      setSeries: [(u) => {
        for (const series of u.series) {
          if (series.label instanceof HTMLElement) {
            series.label.setAttribute('aria-pressed', String(series.show))
          }
        }
      }],
    },
    series: uSeries,
    axes: [
      {
        stroke: chartColors.axis,
        font: '14px "Atkinson Hyperlegible", sans-serif',
        grid: { stroke: chartColors.grid, width: 1 },
        ticks: { stroke: chartColors.grid, width: 1 },
        // Beyond 36 hours, labels show only the date. Allow at most one tick per day.
        space: (_u, _idx, _min, _max, pixels) =>
          spanSec > 36 * 3600 ? Math.max(56, pixels * 86400 / spanSec * 0.95) : 56,
        values: (_u, splits) => splits.map(v => formatChartAxisTick(v, spanSec)),
      },
      {
        stroke: chartColors.axis,
        font: '14px "Atkinson Hyperlegible", sans-serif',
        size: props.compact ? 62 : 72,
        grid: { stroke: chartColors.grid, width: 1 },
        ticks: { stroke: chartColors.grid, width: 1 },
        // Steps such as 0.05 or 0.25 need two decimals, or labels repeat or round wrong.
        values: (_u, splits, _axisIdx, _space, incr) =>
          splits.map(v => (v == null ? '' : `${formatNumber(v, Math.round(incr * 100) % 10 ? 2 : 1)}${unit ? ` ${unit}` : ''}`)),
      },
    ],
    plugins: [drawEventsPlugin],
  }

  const alignedData: uPlot.AlignedData = [
    props.timestamps,
    ...props.series.map(s => s.values),
  ]

  plot = new uPlot(opts, alignedData, el)
}

// Keyed on the element, not onMounted: the container only exists while there is data, and
// on the prerendered landing page it is not there yet when the component mounts.
watch(containerRef, (el) => {
  resizeObserver?.disconnect()
  resizeObserver = null
  if (!el) return
  buildPlot()
  if (typeof ResizeObserver === 'undefined') return
  resizeObserver = new ResizeObserver((entries) => {
    const entry = entries[0]
    if (!entry) return
    if (!plot || !el.contains(plot.root)) {
      buildPlot()
      return
    }
    const nextWidth = Math.max(240, Math.floor(entry.contentRect.width))
    if (nextWidth !== plot.width) {
      plot.setSize({ width: nextWidth, height: props.height })
    }
  })
  resizeObserver.observe(el)
}, { flush: 'post', immediate: true })

watch(
  () => [props.timestamps, props.series, props.events, props.height, props.compact],
  () => {
    nextTick(() => {
      buildPlot()
    })
  },
  { deep: true },
)

onBeforeUnmount(() => {
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  destroyPlot()
})
</script>

<template>
  <div class="w-full min-w-0">
    <div
      v-if="hasData"
      ref="containerRef"
      :role="compact ? 'img' : 'group'"
      :aria-label="ariaLabel"
      class="w-full overflow-hidden"
    />
    <p v-if="hasData" class="sr-only">{{ summary }}</p>
    <div
      v-else
      class="flex items-center justify-center rounded-md border border-border bg-secondary/50 px-4 py-10 text-center text-muted-foreground"
      :style="{ minHeight: `${Math.min(height, 180)}px` }"
    >
      {{ t('Zatím nejsou k dispozici žádná měření pro zvolené období.', 'There are no measurements for this period yet.') }}
    </div>
  </div>
</template>
