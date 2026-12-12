export interface Entity {
  id: string;
  name: string;
  alias: string;
  description: string;
  lifecycle: string[];
  attributes: Attribute[];
  constraints?: Constraint[];
  tags?: string[];
}

export interface Attribute {
  name: string;
  label: string;
  type: string;
  required: boolean;
  unique?: boolean;
  defaultValue?: any;
  enumValues?: string[];
  refEntity?: string;
  refCardinality?: string;
}

export interface Constraint {
  constraintType: string;
  scope: string;
  expression: string;
  violationMessage: string;
  enforcedAt: string;
}

export interface Behavior {
  id: string;
  name: string;
  ownerEntity: string;
  behaviorType: string;
  triggerType: string;
  description?: string;
  preconditions?: string[];
  postconditions?: any[];
  appliedRules?: string[];
  requiredPermissions?: string[];
  producedEvents?: Event[];
}

export interface Rule {
  id: string;
  name: string;
  ruleType: string;
  description?: string;
  inputParams?: any[];
  outputType?: string;
  expression?: string;
  version?: string;
  reusedBy?: string[];
  violationMessage?: string;
}

export interface Event {
  eventId: string;
  eventName: string;
  description?: string;
  producerBehaviorRef?: string;
  producerEntityRef?: string;
  triggerCondition?: string;
  payload?: any[];
  subscriberBehaviorRefs?: string[];
  ordering?: string;
}

export interface UseCase {
  id: string;
  name: string;
  description?: string;
  actors?: string[];
  preconditions?: string[];
  postconditions?: string[];
  primaryFlow?: FlowStep[];
  alternativeFlows?: AlternativeFlow[];
  exceptionFlows?: ExceptionFlow[];
}

export interface Actor {
  actorId: string;
  name: string;
  actorType?: string;
  attributes?: Record<string, any>;
  roles?: string[];
}

export interface Role {
  roleId: string;
  name: string;
  inheritsFrom?: string[];
  permissions?: string[];
}

export interface Permission {
  permissionId: string;
  targetType?: string;
  targetRef?: string;
  dataScope?: string;
  abacCondition?: string;
}

export interface AlternativeFlow {
  id: string;
  name: string;
  triggerAt: string;
  condition: string;
  steps?: FlowStep[];
}

export interface ExceptionFlow {
  id: string;
  name: string;
  triggerAt: string;
  condition: string;
  description: string;
}

export interface FlowStep {
  stepId: string;
  stepType: string;
  behaviorRef?: string;
  description?: string;
  nextSteps?: string[];
  waitForEvent?: string;
  timeout?: string;
  gatewayType?: string;
  condition?: string;
}

export interface Workspace {
  workspaceMeta: {
    directory: string;
    domain: string | null;
  };
  models: {
    objectModel: any;
    behaviorModel: any;
    ruleModel: any;
    eventModel: any;
    scenarioModel: any;
    actorModel: any;
  };
  validation: {
    errors: ValidationError[];
    warnings: ValidationError[];
  };
  fileStats: any;
  extensions: any;
}

export interface ValidationError {
  code: string;
  message: string;
  nodeType?: string;
  nodeId?: string;
  file?: string;
  path?: string;
  severity: string;
}

export interface TreeNode {
  key: string;
  title: string;
  children?: TreeNode[];
  icon?: any;
  nodeType: string;
  nodeId?: string;
  isReference?: boolean;
}
