import { Workspace } from '../types/models';
import { findObjectNode, getObjectNodes } from './modelIndex';

export interface GraphNode {
  id: string;
  label: string;
  cat: string;
  sub: string;
  r: number;
  desc: string;
}

export interface GraphEdge {
  s: string;
  t: string;
  type: string;
  label: string;
  dash: boolean;
}

export interface GraphData {
  nodes: GraphNode[];
  edges: GraphEdge[];
}

export const buildGraphFromWorkspace = (workspace: Workspace): GraphData => {
  const nodes: GraphNode[] = [];
  const edges: GraphEdge[] = [];
  const addedNodes = new Set<string>();

  const addNode = (node: GraphNode) => {
    if (addedNodes.has(node.id)) return;
    addedNodes.add(node.id);
    nodes.push(node);
  };

  // 1. Extract entities from Object Model
  const objectNodes = getObjectNodes(workspace.models.objectModel);
  if (objectNodes.length > 0) {
    objectNodes.forEach((objectNode: any) => {
      const raw = objectNode.raw || {};
      const isCoreEntity = raw.tags?.includes('核心域') || objectNode.kind === 'aggregateRoot';
      const isSupportEntity = raw.tags?.includes('支撑域') || objectNode.kind === 'masterEntity';
      
      addNode({
        id: objectNode.id,
        label: objectNode.name,
        cat: 'entity',
        sub: isCoreEntity ? 'entity_core' : (isSupportEntity ? 'entity_support' : 'entity_core'),
        r: objectNode.kind === 'aggregate' ? 30 : (isCoreEntity ? 28 : 18),
        desc: raw.description || objectNode.kind
      });
    });
  }

  // 2. Extract relations from Object Model
  if (workspace.models.objectModel?.relations) {
    workspace.models.objectModel.relations.forEach((rel: any) => {
      const relType = rel.type?.toLowerCase() || 'association';
      edges.push({
        s: rel.sourceEntity,
        t: rel.targetEntity,
        type: relType,
        label: rel.targetRole || '关联',
        dash: relType === 'association'
      });
    });
  }

  if (workspace.models.objectModel?.aggregates) {
    workspace.models.objectModel.aggregates.forEach((aggregate: any) => {
      const aggregateNode = objectNodes.find(node => node.kind === 'aggregate' && node.raw === aggregate);
      const rootNode = objectNodes.find(node => node.kind === 'aggregateRoot' && node.aggregate === aggregate);
      const internalNodes = objectNodes.filter(node => node.kind === 'internalEntity' && node.aggregate === aggregate);

      if (aggregateNode && rootNode) {
        edges.push({
          s: aggregateNode.id,
          t: rootNode.id,
          type: 'composition',
          label: '聚合根',
          dash: false
        });
      }

      internalNodes.forEach(node => {
        if (aggregateNode) {
          edges.push({
            s: aggregateNode.id,
            t: node.id,
            type: 'composition',
            label: '包含',
            dash: false
          });
        }
      });

      (aggregate.rootEntity?.compositions || []).forEach((composition: any) => {
        const target = findObjectNode(workspace, composition.targetEntity);
        if (rootNode && target) {
          edges.push({
            s: rootNode.id,
            t: target.id,
            type: 'composition',
            label: composition.name || composition.alias || '组合',
            dash: false
          });
        }
      });
    });
  }

  // 3. Extract behaviors from Behavior Model
  if (workspace.models.behaviorModel?.behaviors) {
    workspace.models.behaviorModel.behaviors.forEach((behavior: any) => {
      addNode({
        id: behavior.id,
        label: behavior.name,
        cat: 'behavior',
        sub: 'behavior',
        r: 18,
        desc: `${behavior.behaviorType || ''} | ${behavior.triggerType || ''}\n${behavior.description || ''}`
      });

      // Behavior → Entity (owns)
      if (behavior.ownerEntity) {
        const owner = findObjectNode(workspace, behavior.ownerEntity);
        edges.push({
          s: behavior.id,
          t: owner?.id || behavior.ownerEntity,
          type: 'event',
          label: '操作',
          dash: false
        });
      }

      // Behavior → Rules (applies)
      if (behavior.appliedRules && Array.isArray(behavior.appliedRules)) {
        behavior.appliedRules.forEach((ruleId: string) => {
          edges.push({
            s: behavior.id,
            t: ruleId,
            type: 'applies_rule',
            label: '应用',
            dash: true
          });
        });
      }

      // Event chains (behavior → behavior)
      if (behavior.producedEvents && Array.isArray(behavior.producedEvents)) {
        behavior.producedEvents.forEach((eventRef: any) => {
          const eventId = typeof eventRef === 'string' ? eventRef : eventRef?.eventId;
          if (eventId) {
            edges.push({
              s: behavior.id,
              t: eventId,
              type: 'event',
              label: '产生',
              dash: true
            });
          }
        });
      }
    });
  }

  // 4. Extract rules from Rule Model
  if (workspace.models.ruleModel?.rules) {
    workspace.models.ruleModel.rules.forEach((rule: any) => {
      addNode({
        id: rule.id,
        label: rule.name,
        cat: 'rule',
        sub: 'rule',
        r: 16,
        desc: `${rule.ruleType || ''}\n${rule.description || ''}`
      });
    });
  }

  // 5. Extract events from Event Model
  if (workspace.models.eventModel?.events) {
    workspace.models.eventModel.events.forEach((event: any) => {
      addNode({
        id: event.eventId,
        label: event.eventName,
        cat: 'event',
        sub: 'event',
        r: 16,
        desc: event.description || ''
      });

      // Producer Behavior → Event
      if (event.producerBehaviorRef) {
        edges.push({
          s: event.producerBehaviorRef,
          t: event.eventId,
          type: 'event',
          label: '产生',
          dash: true
        });
      }

      // Event → Subscriber Behaviors
      if (event.subscriberBehaviorRefs && Array.isArray(event.subscriberBehaviorRefs)) {
        event.subscriberBehaviorRefs.forEach((behaviorId: string) => {
          edges.push({
            s: event.eventId,
            t: behaviorId,
            type: 'event',
            label: '订阅',
            dash: true
          });
        });
      }
    });
  }

  // 6. Extract scenarios from Scenario Model
  if (workspace.models.scenarioModel?.use_cases) {
    workspace.models.scenarioModel.use_cases.forEach((useCase: any) => {
      addNode({
        id: useCase.id,
        label: useCase.name,
        cat: 'scenario',
        sub: 'scenario',
        r: 20,
        desc: useCase.description || ''
      });

      // Scenario → Behaviors (from primaryFlow)
      if (useCase.primaryFlow && Array.isArray(useCase.primaryFlow)) {
        useCase.primaryFlow.forEach((step: any) => {
          if (step.behaviorRef) {
            edges.push({
              s: useCase.id,
              t: step.behaviorRef,
              type: 'triggers',
              label: '调用',
              dash: false
            });
          }
        });
      }
    });
  }

  // 7. Extract actors, roles and permissions
  if (workspace.models.actorModel) {
    (workspace.models.actorModel.actors || []).forEach((actor: any) => {
      addNode({
        id: actor.actorId,
        label: actor.name || actor.actorId,
        cat: 'actor',
        sub: 'actor',
        r: 18,
        desc: actor.actorType || ''
      });

      (actor.roles || []).forEach((roleId: string) => {
        edges.push({
          s: actor.actorId,
          t: roleId,
          type: 'authorization',
          label: '角色',
          dash: false
        });
      });
    });

    (workspace.models.actorModel.roles || []).forEach((role: any) => {
      addNode({
        id: role.roleId,
        label: role.name || role.roleId,
        cat: 'actor',
        sub: 'role',
        r: 16,
        desc: ''
      });

      (role.permissions || []).forEach((permissionId: string) => {
        edges.push({
          s: role.roleId,
          t: permissionId,
          type: 'authorization',
          label: '权限',
          dash: false
        });
      });
    });

    (workspace.models.actorModel.permissions || []).forEach((permission: any) => {
      addNode({
        id: permission.permissionId,
        label: permission.permissionId,
        cat: 'actor',
        sub: 'permission',
        r: 14,
        desc: `${permission.targetType || ''} ${permission.dataScope || ''}`
      });

      const targetRefs = Array.isArray(permission.targetRef) ? permission.targetRef : [permission.targetRef];
      targetRefs.filter(Boolean).forEach((targetRef: string) => {
        edges.push({
          s: permission.permissionId,
          t: targetRef,
          type: 'authorization',
          label: '授权',
          dash: true
        });
      });
    });
  }

  // 8. Extract business processes
  if (workspace.models.scenarioModel?.business_processes) {
    workspace.models.scenarioModel.business_processes.forEach((bp: any) => {
      addNode({
        id: bp.id,
        label: bp.name,
        cat: 'scenario',
        sub: 'scenario',
        r: 22,
        desc: bp.description || ''
      });

      // BP → Use Cases
      if (bp.useCases && Array.isArray(bp.useCases)) {
        bp.useCases.forEach((ucId: string) => {
          edges.push({
            s: bp.id,
            t: ucId,
            type: 'triggers',
            label: '包含',
            dash: false
          });
        });
      }
    });
  }

  return { nodes, edges };
};
