import { ref, watch, unref, Ref, onUnmounted } from 'vue';
import ForceGraph from 'force-graph';
import * as d3 from 'd3';

export interface GraphNode {
  id: string;
  label: string;
  type?: string;
  description?: string;
  color?: string;
  x?: number;
  y?: number;
  fx?: number | null; // 拖拽/力导向的固定 X 坐标
  fy?: number | null; // 固定 Y 坐标
  val?: number;
  [key: string]: any;
}

export interface GraphLink {
  source: string | GraphNode;
  target: string | GraphNode;
  label?: string;
  id?: string;
  [key: string]: any;
}

export interface GraphSettings {
  showNodeLabels: boolean;
  draggable: boolean;
  showEdgeLabels: boolean;
  edgeWidthMin: number;
  edgeWidthMax: number;
}

export interface UseGraphEngineOptions {
  containerRef: Ref<HTMLElement | null>;
  settings: GraphSettings | Ref<GraphSettings>;
  selectedNode: Ref<GraphNode | null>;
  selectedLink: Ref<GraphLink | null>;
  onNodeClick?: (node: GraphNode) => void;
  onLinkClick?: (link: GraphLink) => void;
  onBackgroundClick?: () => void;
}

// 安全获取节点 ID 的辅助函数
const getNodeId = (node: string | GraphNode): string => {
  return typeof node === 'object' ? node.id : node;
};

export function useGraphEngine(options: UseGraphEngineOptions) {
  const {
    containerRef,
    settings,
    selectedNode,
    selectedLink,
    onNodeClick,
    onLinkClick,
    onBackgroundClick,
  } = options;

  let Graph: any = null;
  const isSimulationActive = ref(true);

  // 获取设置的辅助函数（无论是 ref 还是 reactive）
  const getSettings = () => unref(settings);

  const initGraph = (
    nodes: GraphNode[],
    edges: GraphLink[],
    currentLayout: string = 'noOverlap'
  ) => {
    const container = unref(containerRef);
    if (!container) return;

    // 清除之前的内容（安全方式）
    while (container.firstChild) {
      container.removeChild(container.firstChild);
    }

    const width = container.clientWidth;
    const height = container.clientHeight;

    Graph = ForceGraph()(container)
      .width(width)
      .height(height)
      .backgroundColor('rgba(0,0,0,0)')
      .nodeId('id')
      .nodeLabel('label')
      .nodeColor((node: any) => node.color || '#1890FF')
      .nodeRelSize(6)
      .linkColor((link: any) => {
        const s1 = selectedLink.value ? getNodeId(selectedLink.value.source) : null;
        const t1 = selectedLink.value ? getNodeId(selectedLink.value.target) : null;

        if (s1 && t1) {
          const s2 = getNodeId(link.source);
          const t2 = getNodeId(link.target);
          if (s1 === s2 && t1 === t2) return '#f97316'; // 选中时为橙色-500
        }

        if (selectedNode.value) {
          // 如果选中了节点，高亮连接的连线
          const sourceId = getNodeId(link.source);
          const targetId = getNodeId(link.target);
          if (sourceId === selectedNode.value.id || targetId === selectedNode.value.id) {
            return '#f97316';
          }
        }
        return '#e0e0e0'; // 正常状态为浅灰色
      })
      .linkWidth((link: any) => {
        const s1 = selectedLink.value ? getNodeId(selectedLink.value.source) : null;
        const t1 = selectedLink.value ? getNodeId(selectedLink.value.target) : null;

        if (s1 && t1) {
          const s2 = getNodeId(link.source);
          const t2 = getNodeId(link.target);
          if (s1 === s2 && t1 === t2) return 3;
        }

        if (selectedNode.value) {
          const sourceId = getNodeId(link.source);
          const targetId = getNodeId(link.target);
          if (sourceId === selectedNode.value.id || targetId === selectedNode.value.id) {
            return 3;
          }
        }
        return 2; // 默认为粗体
      })
      .linkDirectionalParticles(0)
      .linkCurvature(0.2)
      .graphData({ nodes, links: edges })
      .onNodeClick((node: any) => {
        if (onNodeClick) onNodeClick(node);
      })
      .onLinkClick((link: any) => {
        if (onLinkClick) onLinkClick(link);
      })
      .onBackgroundClick(() => {
        if (onBackgroundClick) onBackgroundClick();
      });

    // 自定义连线 Canvas 对象
    Graph.linkCanvasObject((link: any, ctx: CanvasRenderingContext2D, globalScale: number) => {
      // 优化渲染
      const start = link.source;
      const end = link.target;

      // 确保 source/target 是对象 (由 ForceGraph 解析)
      if (typeof start !== 'object' || typeof end !== 'object') return;

      const linkSourceId = start.id;
      const linkTargetId = end.id;

      let isSelected = false;
      let isLinkSelected = false;

      // 检查此连线是否被显式选中
      if (selectedLink.value) {
        const selectedSourceId = getNodeId(selectedLink.value.source);
        const selectedTargetId = getNodeId(selectedLink.value.target);

        if (linkSourceId === selectedSourceId && linkTargetId === selectedTargetId) {
          isLinkSelected = true;
          isSelected = true;
        } else {
          // 如果选中了连线，这里保留仅绘制选中连线的逻辑
          // "可见性检查：如果选中了连线，隐藏其他"
          // 但之后如果未选中则继续绘制？不，这里直接返回了。
          // 让我们保留原始行为：如果选中了任意连线，仅绘制该连线。
          return;
        }
      }

      // 检查是否连接到选中的节点
      if (!isSelected && selectedNode.value) {
        if (linkSourceId === selectedNode.value.id || linkTargetId === selectedNode.value.id) {
          isSelected = true;
        }
      }

      const currentSettings = getSettings();
      const showLabel = isSelected || currentSettings.showEdgeLabels;

      // 绘制线条
      const curvature = 0.2;
      // 计算二次贝塞尔曲线的控制点
      // 中点
      const mx = (start.x + end.x) / 2;
      const my = (start.y + end.y) / 2;
      // 从起点到终点的向量
      const vx = end.x - start.x;
      const vy = end.y - start.y;
      // 控制点：中点 + 按曲率缩放的垂直向量
      // ((vx, vy) 的垂直向量是 (-vy, vx))
      const cpx = mx - vy * curvature;
      const cpy = my + vx * curvature;

      ctx.beginPath();
      ctx.moveTo(start.x, start.y);
      ctx.quadraticCurveTo(cpx, cpy, end.x, end.y);

      ctx.strokeStyle = isSelected ? '#f97316' : '#e0e0e0';
      ctx.lineWidth = (isSelected ? 3 : 2) / globalScale;
      ctx.stroke();

      // 绘制标签
      if (showLabel && link.label) {
        const fontSize = 10 / globalScale;
        ctx.font = `${fontSize}px Sans-Serif`;

        // 标签位置 (t=0.5 为曲线中点)
        // t 处的贝塞尔点公式: (1-t)^2 * P0 + 2(1-t)t * P1 + t^2 * P2
        // 当 t=0.5: 0.25*P0 + 0.5*P1 + 0.25*P2
        const tx = 0.25 * start.x + 0.5 * cpx + 0.25 * end.x;
        const ty = 0.25 * start.y + 0.5 * cpy + 0.25 * end.y;

        // t=0.5 处的切线角度
        // 导数: 2(1-t)(P1-P0) + 2t(P2-P1)
        // 当 t=0.5: (P1-P0) + (P2-P1) = P2 - P0 = end - start
        // 等等，对于二次贝塞尔曲线，导数是控制向量的线性插值。
        // D(t) = 2(1-t)(P1-P0) + 2t(P2-P1)
        // D(0.5) = 1*(P1-P0) + 1*(P2-P1) = P1 - P0 + P2 - P1 = P2 - P0.
        // 是的，t=0.5 处的切线平行于弦 (end-start).
        // 但是原始代码使用了：
        // const dx = 2 * (1 - t) * (cpx - start.x) + 2 * t * (end.x - cpx);
        // const dy = 2 * (1 - t) * (cpy - start.y) + 2 * t * (end.y - cpy);
        // 这是正确的导数公式。

        const dx = end.x - start.x;
        const dy = end.y - start.y;
        let angle = Math.atan2(dy, dx);

        // 保持文本直立
        if (angle > Math.PI / 2) angle -= Math.PI;
        else if (angle < -Math.PI / 2) angle += Math.PI;

        ctx.save();
        ctx.translate(tx, ty);
        ctx.rotate(angle);
        ctx.textAlign = 'center';
        ctx.textBaseline = 'bottom';
        ctx.fillStyle = '#000000';
        // 将标签稍微抬高到线上方
        ctx.fillText(link.label, 0, -2 / globalScale);
        ctx.restore();
      }
    });

    Graph.nodeCanvasObject(drawNode);

    Graph.linkDirectionalParticles(2);
    Graph.linkDirectionalParticleWidth(2);
    Graph.enableNodeDrag(getSettings().draggable);

    // Apply initial layout
    handleLayoutChange(currentLayout);
  };

  const drawNode = (node: any, ctx: CanvasRenderingContext2D, globalScale: number) => {
    // 可见性检查：如果选中了连线，仅显示连接的节点
    if (selectedLink.value) {
      const sourceId =
        typeof selectedLink.value.source === 'object'
          ? selectedLink.value.source.id
          : selectedLink.value.source;
      const targetId =
        typeof selectedLink.value.target === 'object'
          ? selectedLink.value.target.id
          : selectedLink.value.target;
      if (node.id !== sourceId && node.id !== targetId) {
        return;
      }
    }

    const label = node.label || node.id;
    const baseFontSize = 12;
    const labelFontSize = baseFontSize / globalScale;
    const radius = 6;
    const isSelected = selectedNode.value && selectedNode.value.id === node.id;

    // 1. 绘制外环
    if (isSelected) {
      ctx.beginPath();
      ctx.arc(node.x, node.y, radius + 4, 0, 2 * Math.PI, false);
      ctx.fillStyle = '#f97316';
      ctx.fill();

      ctx.beginPath();
      ctx.arc(node.x, node.y, radius + 1.5, 0, 2 * Math.PI, false);
      ctx.fillStyle = '#ffffff';
      ctx.fill();
    } else {
      ctx.beginPath();
      ctx.arc(node.x, node.y, radius + 2, 0, 2 * Math.PI, false);
      ctx.fillStyle = '#e5e7eb';
      ctx.fill();

      ctx.beginPath();
      ctx.arc(node.x, node.y, radius + 0.5, 0, 2 * Math.PI, false);
      ctx.fillStyle = '#ffffff';
      ctx.fill();
    }

    // 2. 绘制节点主体
    ctx.beginPath();
    ctx.arc(node.x, node.y, radius, 0, 2 * Math.PI, false);
    ctx.fillStyle = '#0000FF';
    ctx.fill();

    // 3. 绘制标签
    if (getSettings().showNodeLabels) {
      const labelX = node.x + radius + 6;
      ctx.font = `${labelFontSize}px Sans-Serif`;

      if (isSelected) {
        const textWidth = ctx.measureText(label).width;
        const paddingX = 6 / globalScale;
        const paddingY = 4 / globalScale;
        const bgWidth = textWidth + paddingX * 2;
        const bgHeight = labelFontSize + paddingY * 2;

        ctx.fillStyle = '#ffffff';
        ctx.shadowColor = 'rgba(0, 0, 0, 0.2)';
        ctx.shadowBlur = 4;
        ctx.shadowOffsetY = 2;

        ctx.fillRect(labelX, node.y - bgHeight / 2, bgWidth, bgHeight);

        ctx.shadowColor = 'transparent';
        ctx.shadowBlur = 0;
        ctx.shadowOffsetY = 0;

        ctx.strokeStyle = '#d1d5db';
        ctx.lineWidth = 1 / globalScale;
        ctx.strokeRect(labelX, node.y - bgHeight / 2, bgWidth, bgHeight);

        ctx.textAlign = 'left';
        ctx.textBaseline = 'middle';
        ctx.fillStyle = '#000000';
        ctx.fillText(label, labelX + paddingX, node.y);
      } else {
        ctx.textAlign = 'left';
        ctx.textBaseline = 'middle';
        ctx.fillStyle = '#1f2937';
        ctx.fillText(label, labelX, node.y);
      }
    }
  };

  const updateGraphSettings = () => {
    if (!Graph) return;
    Graph.nodeCanvasObject(drawNode);
    Graph.enableNodeDrag(getSettings().draggable);
    // 如有必要，刷新以应用更改 (ForceGraph 可能需要触发)
    // 实际上 nodeCanvasObject 更新会在下一帧立即生效
  };

  const handleLayoutChange = (layout: string) => {
    if (!Graph) return;

    const graphData = Graph.graphData();
    const nodes = graphData?.nodes || [];
    const links = graphData?.links || [];

    // 重置力
    Graph.d3Force('charge', null);
    Graph.d3Force('link', null);
    Graph.d3Force('center', null);
    Graph.d3Force('collide', null);
    Graph.d3Force('radial', null);

    // 解锁所有节点
    nodes.forEach((node: any) => {
      node.fx = undefined;
      node.fy = undefined;
    });

    switch (layout) {
      case 'force':
        Graph.d3Force('charge', d3.forceManyBody());
        Graph.d3Force(
          'link',
          d3.forceLink(links).id((d: any) => d.id)
        );
        Graph.d3Force('center', d3.forceCenter());
        Graph.cooldownTicks(Infinity).resumeAnimation();
        isSimulationActive.value = true;
        break;

      case 'forceAtlas':
        Graph.d3Force('charge', d3.forceManyBody().strength(-100));
        Graph.d3Force(
          'link',
          d3
            .forceLink(links)
            .id((d: any) => d.id)
            .distance(50)
        );
        Graph.d3Force('center', d3.forceCenter());
        Graph.cooldownTicks(Infinity).resumeAnimation();
        isSimulationActive.value = true;
        break;

      case 'noOverlap':
        Graph.d3Force('charge', d3.forceManyBody().strength(-30));
        Graph.d3Force(
          'link',
          d3.forceLink(links).id((d: any) => d.id)
        );
        Graph.d3Force('center', d3.forceCenter());
        Graph.d3Force('collide', d3.forceCollide(15));
        Graph.cooldownTicks(Infinity).resumeAnimation();
        isSimulationActive.value = true;
        break;

      case 'random':
        const width = unref(containerRef)?.clientWidth || 800;
        const height = unref(containerRef)?.clientHeight || 600;
        nodes.forEach((node: any) => {
          node.fx = (Math.random() - 0.5) * width;
          node.fy = (Math.random() - 0.5) * height;
          node.x = node.fx;
          node.y = node.fy;
        });
        Graph.cooldownTicks(0);
        isSimulationActive.value = false;
        break;

      case 'circle':
        const R = 300;
        nodes.forEach((node: any, i: number) => {
          const angle = (i / nodes.length) * 2 * Math.PI;
          node.fx = R * Math.cos(angle);
          node.fy = R * Math.sin(angle);
          node.x = node.fx;
          node.y = node.fy;
        });
        Graph.cooldownTicks(0);
        isSimulationActive.value = false;
        break;

      case 'circlePack':
        Graph.d3Force('collide', d3.forceCollide(10));
        Graph.d3Force('charge', d3.forceManyBody().strength(-10));
        Graph.d3Force('center', d3.forceCenter());
        Graph.d3Force('radial', d3.forceRadial(0, 0, 0).strength(0.8));
        Graph.cooldownTicks(Infinity).resumeAnimation();
        isSimulationActive.value = true;
        break;
    }

    if (isSimulationActive.value) {
      if (typeof Graph.d3ReheatSimulation === 'function') {
        Graph.d3ReheatSimulation();
      } else if (typeof Graph.refresh === 'function') {
        Graph.refresh();
      }
    }
  };

  const rotateGraph = (angle: number) => {
    if (!Graph) return;
    const { nodes } = Graph.graphData();
    const cos = Math.cos(angle);
    const sin = Math.sin(angle);

    nodes.forEach((node: any) => {
      const x = node.x || 0;
      const y = node.y || 0;
      node.x = x * cos - y * sin;
      node.y = x * sin + y * cos;

      if (node.fx !== undefined && node.fx !== null) {
        const fx = node.fx;
        const fy = node.fy || 0;
        node.fx = fx * cos - fy * sin;
        node.fy = fx * sin + fy * cos;
      }
    });

    if (!isSimulationActive.value) {
      if (typeof Graph.d3ReheatSimulation === 'function') {
        Graph.d3ReheatSimulation();
      } else if (typeof Graph.refresh === 'function') {
        Graph.refresh();
      }
    }
  };

  const handleZoomIn = () => {
    if (!Graph) return;
    Graph.zoom(Graph.zoom() * 1.2, 400);
  };

  const handleZoomOut = () => {
    if (!Graph) return;
    Graph.zoom(Graph.zoom() * 0.8, 400);
  };

  const handleFitView = () => {
    if (Graph) {
      Graph.zoomToFit(400);
    }
  };

  const toggleSimulation = () => {
    if (!Graph) return;
    isSimulationActive.value = !isSimulationActive.value;
    if (isSimulationActive.value) {
      Graph.resumeAnimation();
    } else {
      Graph.pauseAnimation();
    }
  };

  const resize = () => {
    if (Graph && unref(containerRef)) {
      Graph.width(unref(containerRef)?.clientWidth);
      Graph.height(unref(containerRef)?.clientHeight);
    }
  };

  const centerAt = (x: number, y: number, duration: number) => {
    if (Graph) Graph.centerAt(x, y, duration);
  };

  const zoom = (k: number, duration: number) => {
    if (Graph) Graph.zoom(k, duration);
  };

  // 监听选择变化以更新视觉效果
  // 由于 ForceGraph 是命令式的，我们可能需要触发刷新或重新评估访问器
  watch([selectedNode, selectedLink], () => {
    // 如果我们只是更改选择，如果访问器在每帧都被调用，我们可能不需要做任何事情。
    // 但是，如果模拟停止，我们需要强制渲染一帧。
    if (!isSimulationActive.value && Graph) {
      // 强制渲染
      // Graph.refresh() 可能在所有版本中都不存在，通常只需 tick() 或如果循环正在运行则不需要任何操作
      // 如果使用 linkCanvasObject，它通常在 requestAnimationFrame 上运行。
      // 但如果模拟停止，循环可能会停止？
      // force-graph 在交互时继续渲染。
    }
  });

  onUnmounted(() => {
    if (Graph) {
      if (typeof Graph._destructor === 'function') Graph._destructor();
      Graph = null;
    }
  });

  return {
    initGraph,
    updateGraphSettings,
    handleLayoutChange,
    rotateGraph,
    handleZoomIn,
    handleZoomOut,
    handleFitView,
    toggleSimulation,
    isSimulationActive,
    resize,
    centerAt,
    zoom,
  };
}
