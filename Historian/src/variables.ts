import { systemTagMatcher } from './systemTags';
import { TreeNode } from './tree';
import { ObjectOption } from './types';

/** The objects without the Historian's own health tags, for listing folders. */
export function withoutSystemTags(objects: ObjectOption[]): ObjectOption[] {
  const isSystem = systemTagMatcher(objects);
  return objects.filter((o) => !isSystem(o));
}

/** A dashboard variable as the tree browser shows it. */
export interface DashboardVariable {
  name: string;
  /** Its current values. */
  values: string[];
}

/** "$name" or "${name}" alone: a whole-variable pick. Returns the name, or undefined. */
export function wholeVariableName(id: string): string | undefined {
  return /^\$\{?([A-Za-z0-9_]+)\}?$/.exec(id)?.[1];
}

/** Whether a tag id or pick uses a dashboard variable. */
export function hasVariable(id: string): boolean {
  return /\$(\{[A-Za-z0-9_]|[A-Za-z0-9_])/.test(id);
}

/** "a, b, c and 4 more", for a row's note. */
export function listOf(values: string[], max = 3): string {
  if (values.length === 0) {
    return 'no value';
  }
  const head = values.slice(0, max).join(', ');
  return values.length > max ? `${head} and ${values.length - max} more` : head;
}

/**
 * Whether a folder's ElementId prefix ends with the value at a name
 * boundary: "CNC:CNC01" matches "CNC01" and "CNC:CNC01", not "NC01".
 */
function prefixMatches(prefix: string, value: string): boolean {
  if (!value || !prefix.endsWith(value)) {
    return false;
  }
  const before = prefix.length - value.length;
  return before === 0 || /[:./]/.test(prefix[before - 1]);
}

/** The first folder (nearest the top) whose prefix matches the value. */
export function findFolder(nodes: TreeNode[], value: string): TreeNode | undefined {
  let level = nodes;
  while (level.length > 0) {
    const hit = level.find((n) => !n.isTag && n.prefix !== undefined && prefixMatches(n.prefix, value));
    if (hit) {
      return hit;
    }
    level = level.flatMap((n) => (n.isTag ? [] : n.children));
  }
  return undefined;
}

/**
 * The tag id with the folder's part replaced by the variable:
 * "CNC:CNC01.FeedRate" under CNC01 as $machine gives "CNC:$machine.FeedRate".
 */
export function toPattern(elementId: string, folderPrefix: string, value: string, name: string): string | undefined {
  if (!elementId.startsWith(folderPrefix)) {
    return undefined;
  }
  const rest = elementId.slice(folderPrefix.length);
  const ref = /^[A-Za-z0-9_]/.test(rest) ? '${' + name + '}' : '$' + name;
  return folderPrefix.slice(0, folderPrefix.length - value.length) + ref + rest;
}

/** A variable whose values are folders, shown as a folder in the tree browser. */
export interface FolderVariable extends DashboardVariable {
  /** The folder of the first value that has one, whose tags are shown. */
  example: TreeNode;
  /** A copy of the example folder, labelled $name, whose tags are patterns. */
  tree: TreeNode;
  /** Pattern -> the example tag it was made from, for units and descriptions. */
  examples: Map<string, string>;
}

/** Copies the example folder's subtree with every tag id turned into a pattern. */
export function folderVariable(v: DashboardVariable, nodes: TreeNode[]): FolderVariable | undefined {
  for (const value of v.values) {
    const example = findFolder(nodes, value);
    if (!example?.prefix) {
      continue;
    }
    const prefix = example.prefix;
    const examples = new Map<string, string>();
    const copy = (n: TreeNode, key: string): TreeNode | undefined => {
      if (n.isTag) {
        const pattern = n.elementId && toPattern(n.elementId, prefix, value, v.name);
        if (!pattern) {
          return undefined;
        }
        examples.set(pattern, n.elementId!);
        return { ...n, key, elementId: pattern, tagIds: [pattern], children: [] };
      }
      const children = n.children
        .map((c) => copy(c, `${key}/${c.isTag ? 't' : 'f'}:${c.label}`))
        .filter((c): c is TreeNode => !!c);
      return { ...n, key, elementId: undefined, children, tagIds: children.flatMap((c) => c.tagIds) };
    };
    const tree = copy(example, 'var:' + v.name);
    if (tree && tree.tagIds.length > 0) {
      return { ...v, example, tree: { ...tree, label: '$' + v.name }, examples };
    }
  }
  return undefined;
}

/**
 * Splits the dashboard's variables for the tree browser: those holding tag
 * ids (ticked whole), and those holding folders (opened like a folder).
 * Variables with neither are left out unless the query already uses them.
 */
export function sortVariables(
  variables: DashboardVariable[],
  nodes: TreeNode[],
  tagIds: Set<string>,
  selected: string[]
): { tags: DashboardVariable[]; folders: FolderVariable[] } {
  const tags: DashboardVariable[] = [];
  const folders: FolderVariable[] = [];
  for (const v of variables) {
    if (v.values.some((x) => tagIds.has(x))) {
      tags.push(v);
      continue;
    }
    const f = folderVariable(v, nodes);
    if (f) {
      folders.push(f);
    } else if (selected.some((id) => wholeVariableName(id) === v.name)) {
      tags.push(v);
    }
  }
  return { tags, folders };
}

/** Every folder in the tree that has a prefix, with its path, for the variable editor. */
export function folderPaths(nodes: TreeNode[]): Array<{ prefix: string; path: string; count: number }> {
  const out: Array<{ prefix: string; path: string; count: number }> = [];
  const walk = (list: TreeNode[], path: string[]) => {
    for (const n of list) {
      if (n.isTag) {
        continue;
      }
      const p = [...path, n.label];
      const sub = n.children.filter((c) => !c.isTag).length;
      if (n.prefix && sub > 0) {
        out.push({ prefix: n.prefix, path: p.join(' / '), count: sub });
      }
      walk(n.children, p);
    }
  };
  walk(nodes, []);
  return out;
}

/**
 * The values of a Historian variable. "folders": the folders directly under
 * the parent, by name (CNC01, CNC02), so new ones are picked up. "tags": the
 * picked tags, shown by name with their ElementIds as values.
 */
export function variableOptions(
  mode: 'folders' | 'tags',
  nodes: TreeNode[],
  objects: ObjectOption[],
  parents: string[],
  elementIds: string[]
): { text: string[]; value: string[] } {
  if (mode === 'folders') {
    const names: string[] = [];
    for (const parent of parents) {
      const node = findFolder(nodes, parent);
      for (const c of node?.children ?? []) {
        if (!c.isTag && !names.includes(c.label)) {
          names.push(c.label);
        }
      }
    }
    return { text: names, value: names };
  }
  const byId = new Map(objects.map((o) => [o.elementId, o]));
  const ids = Array.from(new Set(elementIds.filter((id) => id !== '')));
  return { text: ids.map((id) => byId.get(id)?.displayName || id), value: ids };
}
