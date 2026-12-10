<script setup>
import { computed, ref } from 'vue'

// The docs' example domain. Positions are in the 600x340 viewBox.
const graph = {
  nodes: [
    { id: 'alice', name: 'alice', sub: '28', cx: 100, cy: 74, kind: 'person' },
    { id: 'bob', name: 'bob', sub: '35', cx: 100, cy: 168, kind: 'person' },
    { id: 'carol', name: 'carol', sub: '19', cx: 100, cy: 262, kind: 'person' },
    { id: 'graphs', name: 'graphs', sub: 'topic', cx: 430, cy: 168, kind: 'topic' },
  ],
  edges: [
    {
      id: 'alice-graphs',
      d: 'M 152 70 C 240 22, 300 120, 374 162',
      weight: '1.5',
      lx: 258,
      ly: 52,
    },
    {
      id: 'carol-graphs',
      d: 'M 152 266 C 240 314, 300 216, 374 174',
      weight: '3.0',
      lx: 258,
      ly: 286,
    },
  ],
}

const PRESETS = {
  'find-all': {
    label: 'Find all',
    code: 'driver.Model[Person](db).Find()',
    result: '3 persons · alice, bob, carol',
    nodes: ['alice', 'bob', 'carol'],
    edges: [],
  },
  'filter-gt': {
    label: 'Age > 25',
    code: 'driver.Model[Person](db).Where("age", comparator.GT, 25).Find()',
    result: '2 persons · alice, bob',
    nodes: ['alice', 'bob'],
    edges: [],
  },
  'take-alice': {
    label: 'First match',
    code: 'driver.Model[Person](db).Where("email", comparator.EQ, "alice@example.com").Take()',
    result: 'alice',
    nodes: ['alice'],
    edges: [],
  },
  range: {
    label: 'Page 1–2',
    code: 'driver.Model[Person](db).OrderBy("name", driver.Asc).Range(0, 2).Find()',
    result: 'alice, bob',
    nodes: ['alice', 'bob'],
    edges: [],
  },
  'edge-from': {
    label: "Alice's edges",
    code: 'driver.Edge[SubscribesTo](db).From(&alice).Find()',
    result: '1 edge · alice → graphs (1.5)',
    nodes: ['alice', 'graphs'],
    edges: ['alice-graphs'],
  },
  'edge-to': {
    label: 'Edges into graphs',
    code: 'driver.Edge[SubscribesTo](db).To(&graphs).Find()',
    result: '2 edges · alice → graphs (1.5), carol → graphs (3.0)',
    nodes: ['graphs'],
    edges: ['alice-graphs', 'carol-graphs'],
  },
  preload: {
    label: "Alice's topics",
    code: 'driver.Model[Person](db).Preload("Topics").ID(alice.ID)',
    result: 'alice, graphs · preloaded through the 1.5 edge',
    nodes: ['alice', 'graphs'],
    edges: ['alice-graphs'],
  },
}

const props = defineProps({
  presets: { type: Array, default: null },
  compact: { type: Boolean, default: false },
})

const available = computed(() => {
  const ids = Array.isArray(props.presets) && props.presets.length > 0
    ? props.presets
    : Object.keys(PRESETS)
  return ids.filter((id) => PRESETS[id] !== undefined)
})

const active = ref(available.value[0])
const replay = ref(0)
const current = computed(() => PRESETS[active.value])

function select(id) {
  if (id === active.value) {
    replay.value += 1
  } else {
    active.value = id
  }
}
</script>

<template>
  <figure v-if="current" class="qg-card" :class="{ 'qg-compact': compact }">
    <figcaption v-if="!compact" class="qg-caption">
      <strong>The example graph.</strong> The buttons show what each query's
      traversal touches — an illustrative view of the docs' seeded domain.
    </figcaption>

    <svg
      class="qg-svg"
      viewBox="0 0 600 340"
      role="img"
      aria-labelledby="qg-title"
    >
      <title id="qg-title">The docs' example graph: alice, bob, and carol as people, with a graphs topic and subscribes_to edges.</title>
      <defs>
        <marker
          id="qg-arrowhead"
          viewBox="0 0 10 10"
          refX="9"
          refY="5"
          markerWidth="7"
          markerHeight="7"
          orient="auto-start-reverse"
        >
          <path d="M 0 0 L 10 5 L 0 10 z" class="qg-arrowhead" />
        </marker>
      </defs>
      <g :key="`scene-${active}-${replay}`">
        <g
          v-for="(edge, i) in graph.edges"
          :key="edge.id"
          class="qg-edge"
          :class="{
            'qg-dim': !current.edges.includes(edge.id),
            'qg-hit': current.edges.includes(edge.id),
          }"
          :style="{ '--qg-i': i }"
        >
          <path :d="edge.d" marker-end="url(#qg-arrowhead)" />
          <text :x="edge.lx" :y="edge.ly">{{ edge.weight }}</text>
        </g>
        <g
          v-for="(node, i) in graph.nodes"
          :key="node.id"
          class="qg-node"
          :class="{
            'qg-dim': !current.nodes.includes(node.id),
            'qg-hit': current.nodes.includes(node.id),
          }"
          :style="{ '--qg-i': i }"
          :transform="`translate(${node.cx} ${node.cy})`"
        >
          <rect x="-52" y="-26" width="104" height="52" rx="12" />
          <text class="qg-name" y="-2">{{ node.name }}</text>
          <text class="qg-sub" y="16">{{ node.sub }}</text>
        </g>
      </g>
    </svg>

    <div v-if="available.length > 1" class="qg-actions" role="group" aria-label="Query presets">
      <button
        v-for="id in available"
        :key="id"
        type="button"
        :aria-pressed="id === active ? 'true' : 'false'"
        @click="select(id)"
      >
        {{ PRESETS[id].label }}
      </button>
    </div>

    <p class="qg-code"><span>Query</span><code>{{ current.code }}</code></p>
    <p class="qg-result" aria-live="polite"><span>Result</span>{{ current.result }}</p>
  </figure>
</template>

<style scoped>
.qg-card {
  margin: 1.25rem 0;
  padding: 0.85rem 1rem 0.8rem;
  border: 1px solid var(--vp-c-divider);
  border-radius: 12px;
  background-color: var(--vp-c-bg-soft);
}

.qg-caption {
  margin: 0 0 0.25rem;
  color: var(--vp-c-text-2);
  font-size: 13px;
  line-height: 1.5;
}

.qg-caption strong {
  color: var(--vp-c-text-1);
}

.qg-svg {
  display: block;
  width: 100%;
  max-width: 600px;
  height: auto;
  margin: 0 auto;
}

.qg-node rect {
  fill: var(--vp-c-bg);
  stroke: var(--vp-c-divider);
  stroke-width: 1.5;
  transition: stroke 0.2s ease, fill-opacity 0.2s ease, opacity 0.2s ease;
}

.qg-node .qg-name {
  fill: var(--vp-c-text-1);
  font-size: 13px;
  font-weight: 600;
  text-anchor: middle;
  font-family: var(--vp-font-family-base);
}

.qg-node .qg-sub {
  fill: var(--vp-c-text-2);
  font-size: 11px;
  text-anchor: middle;
  font-family: var(--vp-font-family-base);
}

.qg-node.qg-hit rect {
  stroke: var(--vp-c-brand-1);
  stroke-width: 2.5;
  fill: var(--vp-c-brand-1);
  fill-opacity: 0.1;
  animation: qg-pop 0.45s ease both;
  animation-delay: calc(var(--qg-i, 0) * 80ms);
}

.qg-node.qg-hit .qg-name {
  fill: var(--vp-c-brand-1);
}

.qg-node.qg-dim {
  opacity: 0.35;
}

.qg-edge path {
  fill: none;
  stroke: var(--vp-c-text-3);
  stroke-width: 1.75;
}

.qg-edge text {
  fill: var(--vp-c-text-3);
  font-size: 11px;
  text-anchor: middle;
  font-family: var(--vp-font-family-base, sans-serif);
}

.qg-edge.qg-hit path {
  stroke: var(--vp-c-brand-1);
  stroke-width: 2.25;
  stroke-dasharray: 5 5;
  animation: qg-dash 0.9s linear infinite;
}

.qg-edge.qg-hit text {
  fill: var(--vp-c-brand-1);
  font-weight: 600;
}

.qg-edge.qg-dim {
  opacity: 0.35;
}

.qg-arrowhead {
  fill: var(--vp-c-text-3);
}

.qg-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.4rem 0.5rem;
  margin: 0.5rem 0 0.4rem;
}

.qg-actions button {
  border: 1px solid var(--vp-c-divider);
  border-radius: 6px;
  background-color: var(--vp-c-bg);
  color: var(--vp-c-text-1);
  padding: 0.35rem 0.7rem;
  font-size: 13px;
  line-height: 1.4;
  cursor: pointer;
}

.qg-actions button:hover {
  border-color: var(--vp-c-brand-1);
  color: var(--vp-c-brand-1);
}

.qg-actions button:focus-visible {
  outline: 2px solid var(--vp-c-brand-2);
  outline-offset: 2px;
}

.qg-actions button[aria-pressed='true'] {
  border-color: var(--vp-c-brand-1);
  color: var(--vp-c-brand-1);
  font-weight: 600;
}

.qg-code {
  display: flex;
  gap: 0.5rem;
  align-items: baseline;
  margin: 0.5rem 0 0;
  padding: 0.5rem 0.6rem;
  overflow-x: auto;
  white-space: pre-wrap;
  border: 1px solid var(--vp-c-divider);
  border-radius: 8px;
  background-color: var(--vp-c-bg);
  font-family: var(--vp-font-family-mono);
  font-size: 12.5px;
  color: var(--vp-c-text-1);
}

.qg-code span,
.qg-result span {
  flex: none;
  font-family: var(--vp-font-family-base);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--vp-c-text-3);
}

.qg-code code {
  background: none;
  color: inherit;
  padding: 0;
}

.qg-result {
  display: flex;
  gap: 0.5rem;
  align-items: baseline;
  margin: 0.4rem 0 0;
  font-size: 13px;
  color: var(--vp-c-text-2);
}

.qg-compact .qg-svg {
  max-width: 560px;
}

@keyframes qg-pop {
  0% {
    fill-opacity: 0;
    stroke-width: 1.5;
  }
  60% {
    fill-opacity: 0.18;
    stroke-width: 4;
  }
  100% {
    fill-opacity: 0.1;
    stroke-width: 2.5;
  }
}

@keyframes qg-dash {
  to {
    stroke-dashoffset: -20;
  }
}

@media (prefers-reduced-motion: reduce) {
  .qg-node.qg-hit rect,
  .qg-edge.qg-hit path {
    animation: none;
  }
}
</style>
