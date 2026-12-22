/**
 * 量潮学习管理领域模型。
 *
 * 单一事实源：docs/specification（quanttide-specification-of-learning-management），
 * 字段与 JSON 契约一一对应（snake_case），不做 case 转换层。
 *
 * 核心模型：Class、Enrollment、Learner、LearnArtifact。
 */

/** 班级生命周期三态枚举。 */
export type ClassStatus = "recruiting" | "running" | "closed";

/** Learner（学习者）：学习管理领域的学习者主体，不复制账号资料。 */
export interface Learner {
  /** 本领域学习者 ID */
  id: string;
  /** 可选，qtcloud-auth sub；非空时与学习者一一对应 */
  user_id?: string;
  /** 可选，展示名称（真名口径） */
  name?: string;
  /** 可选，学员卡右上角计数文案 */
  badge?: string;
  /** 可选，学员卡导语（公开展示） */
  bio?: string;
  /** 可选，内部管理备注（不进入匿名公开读） */
  note?: string;
}

/** ClassSignup（班级报名入口展示投影）。 */
export interface ClassSignup {
  /** 报名入口文案 */
  label: string;
  /** 报名入口链接 */
  href: string;
}

/** ClassSection（班级分区块展示投影）。 */
export interface ClassSection {
  /** 区块标题 */
  label: string;
  /** 区块条目 */
  items: string[];
}

/** Class（班级）：教学组织与招生的核心对象；展示投影随 Class 实体。 */
export interface Class {
  /** 班级标识（与 qtclass 侧车班级 id 一致） */
  id: string;
  /** → 课程云 Course.id */
  course: string;
  /** 班级名称 */
  name: string;
  /** 三态，只进不退、逐级迁移 */
  status: ClassStatus;
  /** 可选，开班日期或说明（自由文案） */
  start?: string;
  /** 可选，招生限额（自由文案，如“免费 3~5 名”） */
  quota?: string;
  /** 可选，报名窗口（自由文案） */
  window?: string;
  /** 可选，报名条件（自由文案） */
  apply?: string;
  /** 可选，报名入口展示投影 */
  signup?: ClassSignup;
  /** 可选，班级备注展示投影 */
  note?: string;
  /** 可选，班级分区块展示投影 */
  sections?: ClassSection[];
  /** 创建时间（ISO 8601） */
  created_at?: string;
  /** 更新时间（ISO 8601） */
  updated_at?: string;
}

/** Enrollment（报名）：班级学员归属；同一班级同一学员幂等。 */
export interface Enrollment {
  /** → Class.id */
  class_id: string;
  /** → Learner.id */
  learner_id: string;
  /** 报名时的展示快照 */
  username: string;
  /** 报名时间（ISO 8601） */
  created_at?: string;
}

/** LearnArtifact（学生作品）：学习过程中形成的作品及其班级归属，只引用办公云 Artifact。 */
export interface LearnArtifact {
  /** 作品标识 */
  id: string;
  /** → Learner.id */
  learner_id: string;
  /** → Class.id */
  class_id: string;
  /** 可选，作品所属班级展示名（如“AI编程班”） */
  class_name?: string;
  /** 作品名 */
  title: string;
  /** 一句话说明 */
  note: string;
  /** 作品状态（已完成 / 进行中 / 已同步 / 已收录 / 已封版 / 配套材料） */
  state: string;
  /** 作品地址 */
  url: string;
  /** 可选，链接文案（如“打开作品 →”） */
  action?: string;
  /** 可选，→ 办公云 Artifact.id 列表；一个学习成果可关联多个产物 */
  artifact_refs?: string[];
}
