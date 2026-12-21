import type { Domain, Overview, Pulse } from "./mygo";

export const previewOverview: Overview = {
  brand: "USCREEN",
  title: "启航 · 五大业务领域",
  subtitle: "构建贯通协同、执行有力的现代企业体系",
  news: [
    "集团数字展厅正式启用，五大业务领域全景呈现",
    "智能制造产线完成第 1000 万件产品下线",
    "绿色能源装机容量同比增长 28%",
    "全球贸易网络覆盖 60 个国家和地区",
    "创新研发投入强度连续三年保持两位数增长",
  ],
};

export const previewDomains: Domain[] = [
  {
    id: "intelligent",
    title: "智能制造",
    en: "INTELLIGENT MANUFACTURING",
    tag: "三位一体",
    summary: "以智能产线为底座，贯通研发、制造与交付，让每一次生产都可感知、可追溯、可优化。",
    highlights: ["全流程数字孪生，实时映射产线状态", "柔性排程与工艺参数自适应调优", "从原料到交付的质量数据全链追溯"],
    images: ["/media/d1-1.svg", "/media/d1-2.svg"],
    video: "/media/showcase.mp4",
  },
  {
    id: "green",
    title: "绿色能源",
    en: "GREEN ENERGY",
    tag: "链上协同",
    summary: "从清洁发电到智慧储能，构建源网荷储一体化体系，让每一度电都流向更需要的地方。",
    highlights: ["风光储多能互补，区域能源协同调度", "碳排放全景监测与绿色供应链核算", "储能站云端运维，故障提前预警"],
    images: ["/media/d2-1.svg", "/media/d2-2.svg"],
    video: "/media/showcase.mp4",
  },
  {
    id: "digital",
    title: "数字服务",
    en: "DIGITAL SERVICE",
    tag: "动态编组",
    summary: "以数据中台连接业务与服务，用统一的数字底座快速响应客户需求，持续迭代体验。",
    highlights: ["一云多端，服务能力按需动态编组", "客户旅程全触点数字化运营", "数据资产治理与安全合规并重"],
    images: ["/media/d3-1.svg", "/media/d3-2.svg"],
    video: "/media/showcase.mp4",
  },
  {
    id: "trade",
    title: "全球贸易",
    en: "GLOBAL TRADE",
    tag: "项目牵引",
    summary: "覆盖 60 个国家和地区的贸易网络，以项目为牵引组织资源，让交付跨越时区与语言。",
    highlights: ["端到端跨境履约，订单全程可视化", "多币种结算与全局供应链风控", "本地化服务团队与合作伙伴网络"],
    images: ["/media/d4-1.svg", "/media/d4-2.svg"],
    video: "/media/showcase.mp4",
  },
  {
    id: "innovation",
    title: "创新研发",
    en: "INNOVATION & R&D",
    tag: "先锋团队",
    summary: "以研究院为核心，联合高校与产业链伙伴，把前沿技术持续转化为可落地的产品能力。",
    highlights: ["三大研究院与联合实验室协同攻关", "专利与技术标准双轮驱动", "从概念验证到规模化的创新管道"],
    images: ["/media/d5-1.svg", "/media/d5-2.svg"],
    video: "/media/showcase.mp4",
  },
];

const startedAt = Date.now();

export function previewPulse(): Pulse {
  const elapsed = (Date.now() - startedAt) / 1000;
  const now = new Date();
  const pad = (value: number) => String(value).padStart(2, "0");
  const weekdays = ["星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"];
  return {
    clock: `${pad(now.getHours())}:${pad(now.getMinutes())}:${pad(now.getSeconds())}`,
    date: `${now.getFullYear()}年${pad(now.getMonth() + 1)}月${pad(now.getDate())}日 · ${weekdays[now.getDay()]}`,
    online: Math.round(1260 + 48 * Math.sin(elapsed / 11) + 18 * Math.sin(elapsed / 3.1)),
    visits: 38214 + Math.floor(elapsed * 1.6),
    sync: 99.95 - 0.04 * Math.abs(Math.sin(elapsed / 7)),
  };
}
