"use client";

import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
  type ReactNode,
} from "react";
import {
  ReactFlow,
  ReactFlowProvider,
  Background,
  BackgroundVariant,
  MiniMap,
  useNodesState,
  useEdgesState,
  useReactFlow,
  useViewportStore,
  type Node,
  type Edge,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import { useTheme } from "next-themes";
import { capturePng, cssVar } from "@/features/canvas/lib/capture";
import { imageName } from "@/shared/lib/image-name";
import { ImageDown, Loader2, Maximize, Network, TriangleAlert } from "lucide-react";
import { Tooltip } from "@/shared/ui/tooltip";
import { EmptyState } from "@/shared/ui/empty-state";
import { buildCanvasGraph, getNodeHeight, NODE_WIDTH, reapplyLayout } from "@/features/canvas/lib/canvas-utils";
import { Button } from "@/shared/ui/button";
import { useToast } from "@/shared/ui/toast";
import { useSchema } from "@/shared/hooks/use-schema";
import { GroupOverlay } from "@/features/canvas/_components/group-overlay";
import { RemeasureCards } from "@/features/canvas/_components/table-node";
import { edgeTypes, nodeTypes } from "@/features/canvas/_components/flow-types";
import { centreBeside, firstView, zoomLabel, type GroupLink } from "@/features/canvas/lib/overview";
import { DetailsCard } from "@/features/canvas/_components/details-card";
import type { GroupNodeData, RelationEdgeData, TableNodeData } from "@/features/canvas/types";
import { Relation } from "@/shared/types/schema";
import { DatabaseProvider } from "@/shared/types/provider";
import { studioSession } from "@/shared/lib/session-storage";
import { useCanvasFocus } from "@/features/canvas/lib/focus-store";
import { PHONE, useMediaQuery } from "@/shared/hooks/use-media-query";

// The details card's width plus its margin and a gap: the stage left of it is what shows.
const CARD_SPACE = 304 + 12 + 12;
const reducedMotion = () => typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

/** Zoom level, fit, layout and image: one row beside the minimap. */
// On a narrow diagram the labels give way to icons, so the row clears the details card.
function Control({ icon, label, onClick, disabled }: { icon: ReactNode; label: string; onClick: () => void; disabled?: boolean }) {
  return (
    <Tooltip label={label}>
      <Button size="sm" className="shadow-card @max-4xl:px-2" onClick={onClick} disabled={disabled}>
        <span className="hidden @max-4xl:contents">{icon}</span>
        <span className="@max-4xl:sr-only">{label}</span>
      </Button>
    </Tooltip>
  );
}

function CanvasControls({ base, onFit, onAutoLayout, onSavePng, savingPng }: { base: number; onFit: () => void; onAutoLayout: () => void; onSavePng: () => void; savingPng: boolean }) {
  const zoom = useViewportStore((s) => s.transform[2]);
  return (
    <div data-export-exclude="true" className="absolute bottom-4 left-50 z-10 flex items-center gap-1.5">
      <span className="inline-flex h-7.5 min-w-14 items-center justify-center rounded-control border border-line-strong bg-panel px-2.5 text-label text-fg-muted tabular-nums shadow-card">
        <span className="sr-only">Zoom </span>
        {zoomLabel(zoom, base)}
      </span>
      <Control icon={<Maximize aria-hidden />} label="Fit schema" onClick={onFit} />
      <Control icon={<Network aria-hidden />} label="Auto-layout" onClick={onAutoLayout} />
      <Control icon={<ImageDown aria-hidden />} label="Save as PNG" onClick={onSavePng} disabled={savingPng} />
    </div>
  );
}
type CanvasNode = Node<TableNodeData> | Node<GroupNodeData>;

// Regions sit behind their tables and let clicks and drags through to the canvas.
const withRegions = (groups: Node<GroupNodeData>[], tables: Node<TableNodeData>[]): CanvasNode[] => [
  ...groups.map((g) => ({ ...g, style: { pointerEvents: "none" as const } })),
  ...tables,
];


const emptySubscribe = () => () => {};

interface CanvasStudioProps {
  /** The workspace's selected table; the diagram follows it. */
  selectedTable: string | null;
  onSelectTable: (table: string | null) => void;
  detailsOpen: boolean;
  onCloseDetails: () => void;
  onOpenData: (table: string) => void;
}

export default function CanvasStudio(props: CanvasStudioProps) {
  return (
    <ReactFlowProvider>
      <CanvasInner {...props} />
    </ReactFlowProvider>
  );
}

function CanvasInner({ selectedTable: selectedName, onSelectTable, detailsOpen, onCloseDetails, onOpenData }: CanvasStudioProps) {
  const [nodes, setNodes, onNodesChange] = useNodesState<CanvasNode>([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState<
    Edge<RelationEdgeData>
  >([]);
  const [graphReady, setGraphReady] = useState(false);
  // On a phone the details card is a bottom sheet, so a selected table centres in the whole pane.
  const phone = useMediaQuery(PHONE);
  const [overview, setOverview] = useState<{ groups: Node<GroupNodeData>[]; links: GroupLink[] }>({ groups: [], links: [] });
  const [selectedRelation, setSelectedRelation] = useState<Relation | null>(
    null,
  );
  const [isGeneratingPng, setIsGeneratingPng] = useState(false);

  const canvasWrapperRef = useRef<HTMLDivElement>(null);
  const { getViewport, setViewport, getNodes, getNodesBounds, fitView, viewportInitialized } = useReactFlow();
  // Set when the selection came from a click here, so the view does not jump.
  const clickedRef = useRef<string | null>(null);
  const viewSetRef = useRef(false);
  // The opening zoom, which the readout calls 100%.
  const [baseZoom, setBaseZoom] = useState(1);
  const [viewTries, setViewTries] = useState(0);
  // A table already chosen when the diagram opens is lit, not flown to.
  const openedOnRef = useRef<string | null>(null);
  const { resolvedTheme } = useTheme();

  const { data: schema, isLoading, isError } = useSchema();
  const selectedTable = useMemo(
    () => schema?.tables.find((t) => t.name === selectedName) ?? null,
    [schema, selectedName],
  );
  const tableIds = useMemo(() => schema?.tables.map((t) => t.name) ?? [], [schema]);
  const setHovered = useCanvasFocus((s) => s.setHovered);
  const setFocusSelected = useCanvasFocus((s) => s.setSelected);
  useEffect(() => () => useCanvasFocus.getState().reset(), []);

  const provider = useSyncExternalStore<DatabaseProvider>(
    emptySubscribe,
    () =>
      studioSession.provider() ??
      "postgres",
    () => "postgres",
  );

  useEffect(() => {
    if (!schema) return;
    buildCanvasGraph(schema, provider).then(({ nodes, edges, groups, links }) => {
      setNodes(withRegions(groups, nodes));
      setEdges(edges);
      setOverview({ groups, links });
      setGraphReady(true);
    });
  }, [schema, provider, setNodes, setEdges]);

  // The opening view, once. Regions cover every table, so their bounds need no measuring.
  useEffect(() => {
    const pane = canvasWrapperRef.current;
    if (!graphReady || !viewportInitialized || viewSetRef.current || !pane || !overview.groups.length) return;
    viewSetRef.current = true;
    const b = getNodesBounds(overview.groups);
    const tables = overview.groups.reduce((n, g) => n + g.data.count, 0);
    const room = { w: pane.clientWidth, h: pane.clientHeight };
    // A group is named after its most-linked table: open on the largest group's.
    const largest = overview.groups.filter((g) => !g.data.unlinked).sort((x, y) => y.data.count - x.data.count)[0];
    const hub = largest && getNodes().find((n): n is Node<TableNodeData> => n.id === largest.data.name && n.type === "tableNode");
    const start = hub && {
      group: { x: largest.position.x, y: largest.position.y, w: largest.width ?? 0, h: largest.height ?? 0 },
      hub: { x: hub.position.x, y: hub.position.y, w: NODE_WIDTH, h: getNodeHeight(hub.data.table.fields.length) },
    };
    const view = firstView({ x: b.x, y: b.y, w: b.width, h: b.height }, room, tables, start || undefined);
    openedOnRef.current = selectedName;
    // Dropped while React Flow remounts its zoom handler (dev StrictMode): try again.
    void setViewport(view).then((applied) => {
      if (applied) return setBaseZoom(view.zoom);
      viewSetRef.current = false;
      if (viewTries < 5) setTimeout(() => setViewTries((n) => n + 1), 50);
    });
  }, [graphReady, viewportInitialized, viewTries, overview, getNodes, getNodesBounds, setViewport, selectedName]);

  useEffect(() => setFocusSelected(selectedName), [selectedName, setFocusSelected]);

  useEffect(() => {
    const near: Record<string, string[]> = {};
    for (const r of schema?.relations ?? []) {
      if (r.sourceTable === r.targetTable) continue;
      (near[r.sourceTable] ??= []).push(r.targetTable);
      (near[r.targetTable] ??= []).push(r.sourceTable);
    }
    useCanvasFocus.getState().setNeighbours(near);
  }, [schema]);

  // A table chosen elsewhere (sidebar, links) is brought into view beside the details card.
  useEffect(() => {
    const pane = canvasWrapperRef.current;
    if (!graphReady || !selectedName || !pane) return;
    if (clickedRef.current === selectedName) return;
    if (openedOnRef.current === selectedName) return;
    openedOnRef.current = null;
    const node = getNodes().find((n): n is Node<TableNodeData> => n.id === selectedName && n.type === "tableNode");
    if (!node) return;
    const box = { x: node.position.x, y: node.position.y, w: NODE_WIDTH, h: getNodeHeight(node.data.table.fields.length) };
    const room = { w: pane.clientWidth, h: pane.clientHeight };
    setViewport(centreBeside(box, room, detailsOpen && !phone ? CARD_SPACE : 0, getViewport().zoom), { duration: reducedMotion() ? 0 : 300 });
  }, [graphReady, selectedName, detailsOpen, phone, getNodes, getViewport, setViewport]);

  const selectNode = useCallback(
    (id: string) => {
      setSelectedRelation(null);
      clickedRef.current = id;
      onSelectTable(id);
      setEdges((eds) => eds.map((e) => ({ ...e, selected: false })));
    },
    [setEdges, onSelectTable],
  );
  const handleNodeClick = useCallback(
    (_: React.MouseEvent, node: CanvasNode) => {
      if (node.type === "tableNode") selectNode(node.id);
    },
    [selectNode],
  );
  // Enter or Space on a focused card selects it, as a click does; keys inside the card are left alone.
  function handleKeyDown(e: React.KeyboardEvent) {
    const el = e.target as HTMLElement;
    if ((e.key !== "Enter" && e.key !== " ") || !el.classList.contains("react-flow__node-tableNode")) return;
    e.preventDefault();
    const id = el.dataset.id;
    if (id) selectNode(id);
  }

  const handleEdgeClick = useCallback(
    (_: React.MouseEvent, edge: Edge<RelationEdgeData>) => {
      if (edge.data?.relation) setSelectedRelation(edge.data.relation);
      setNodes((nds) => nds.map((n) => ({ ...n, selected: false })));
    },
    [setNodes],
  );

  const handlePaneClick = useCallback(() => {
    setSelectedRelation(null);
    clickedRef.current = null;
    onSelectTable(null);
  }, [onSelectTable]);

  const toast = useToast();
  const handleAutoLayout = useCallback(async () => {
    if (!schema) return;
    const laid = await reapplyLayout(schema, provider);
    setNodes(withRegions(laid.groups, laid.nodes));
    setEdges(laid.edges);
    setOverview({ groups: laid.groups, links: laid.links });
  }, [schema, provider, setNodes, setEdges]);

  const handleGeneratePng = useCallback(async () => {
    if (!canvasWrapperRef.current) return;

    setIsGeneratingPng(true);

    const wrapper = canvasWrapperRef.current;
    const previousViewport = getViewport();
    const allNodes = getNodes();

    const previousStyle = {
      width: wrapper.style.width,
      height: wrapper.style.height,
      position: wrapper.style.position,
    };

    try {
      const bounds = getNodesBounds(allNodes);
      const padding = 60;
      const exportZoom = 1;

      const imageWidth = Math.ceil(bounds.width * exportZoom + padding * 2);
      const imageHeight = Math.ceil(bounds.height * exportZoom + padding * 2);

      // resize wrapper to match the full diagram bounds
      wrapper.style.width = `${imageWidth}px`;
      wrapper.style.height = `${imageHeight}px`;

      setViewport(
        {
          x: -bounds.x * exportZoom + padding,
          y: -bounds.y * exportZoom + padding,
          zoom: exportZoom,
        },
        { duration: 0 },
      );

      await new Promise((resolve) => setTimeout(resolve, 250));

      const dataUrl = await capturePng(wrapper, { w: imageWidth, h: imageHeight }, cssVar("--nx-ground"));

      const link = document.createElement("a");
      link.href = dataUrl;
      link.download = imageName(studioSession.projectName(), "all", null);
      link.click();
    } catch (err) {
      console.error("PNG export failed:", err);
      toast({ title: "Could not save the image", description: String(err), tone: "danger" });
    } finally {
      wrapper.style.width = previousStyle.width;
      wrapper.style.height = previousStyle.height;
      setViewport(previousViewport, { duration: 0 });
      setIsGeneratingPng(false);
    }
  }, [getViewport, setViewport, getNodes, getNodesBounds, toast]);

  if (isError) {
    return (
      <div className="grid h-full w-full place-items-center bg-ground">
        <EmptyState icon={<TriangleAlert aria-hidden />} title="The schema did not load">
          Check the connection, then reload the page.
        </EmptyState>
      </div>
    );
  }

  if (isLoading || !graphReady) {
    return (
      <div role="status" className="grid h-full w-full place-items-center bg-ground text-body text-fg-subtle">
        <span className="flex items-center gap-2.5">
          <Loader2 aria-hidden className="size-4 motion-safe:animate-spin" />
          Arranging the schema…
        </span>
      </div>
    );
  }

  return (
    <div className="@container relative w-full h-full overflow-hidden">
      <CanvasControls
        base={baseZoom}
        onFit={() => fitView({ padding: "4%", duration: reducedMotion() ? 0 : 300 })}
        onAutoLayout={handleAutoLayout}
        onSavePng={handleGeneratePng}
        savingPng={isGeneratingPng}
      />

      {detailsOpen && (
        <DetailsCard
          table={selectedRelation ? null : selectedTable}
          relation={selectedRelation}
          tables={schema?.tables ?? []}
          relations={schema?.relations ?? []}
          onSelectTable={(name) => {
            setSelectedRelation(null);
            onSelectTable(name);
          }}
          onOpenData={onOpenData}
          onClose={onCloseDetails}
        />
      )}

      <div ref={canvasWrapperRef} className="absolute inset-0" onKeyDown={handleKeyDown}>
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodeClick={handleNodeClick}
          onEdgeClick={handleEdgeClick}
          onPaneClick={handlePaneClick}
          onNodeMouseEnter={(_, node) => node.type === "tableNode" && setHovered(node.id)}
          onNodeMouseLeave={() => setHovered(null)}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          nodeTypes={nodeTypes}
          edgeTypes={edgeTypes}
          forceColorMode={resolvedTheme === "light" ? "light" : "dark"} // follow the app theme, not the OS
          onlyRenderVisibleElements
          minZoom={0.02} // low enough that the first view fits a few hundred tables
          maxZoom={2}
          // React Flow asks non-Pro users to keep its attribution; top centre is clear of panels.
          attributionPosition="top-center">
          <GroupOverlay groups={overview.groups} links={overview.links} />
          <RemeasureCards ids={tableIds} />
          <Background variant={BackgroundVariant.Dots} gap={18} size={1} color="var(--nx-grid-dot)" bgColor="var(--nx-ground)" />
          <MiniMap
            position="bottom-left"
            className="max-sm:hidden"
            nodeColor={(n) => (n.type === "groupNode" ? "var(--nx-sunk)" : n.id === selectedName ? "var(--nx-accent)" : "var(--nx-line-strong)")}
            nodeBorderRadius={4}
            maskColor="color-mix(in srgb, var(--nx-ground) 70%, transparent)"
            style={{ background: "var(--nx-panel)", border: "1px solid var(--nx-line-strong)", borderRadius: "var(--radius-card)", width: 168, height: 104 }}
          />
        </ReactFlow>
      </div>
    </div>
  );
}
