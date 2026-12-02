import React, { useEffect, useMemo, useState } from 'react';
import { QueryEditorProps, SelectableValue } from '@grafana/data';
import { Button, InlineField, MultiCombobox, RadioButtonGroup, Stack, Text } from '@grafana/ui';

import type { DataSource } from '../datasource';
import { buildTree } from '../tree';
import { I3xOptions, I3xQuery, ObjectOption, VariableMode } from '../types';
import { folderPaths, hasVariable, listOf, variableOptions, withoutSystemTags } from '../variables';
import { TagBrowser } from './TagBrowser';

type Props = QueryEditorProps<DataSource, I3xQuery, I3xOptions, I3xQuery>;

const modes: Array<SelectableValue<VariableMode>> = [
  {
    label: 'Folders',
    value: 'folders',
    description: 'The folders under a parent, such as every machine under CNC. New folders are picked up.',
  },
  { label: 'Tags', value: 'tags', description: 'Tags picked in the tree browser, shown by name' },
];

const LABEL_WIDTH = 14;

/**
 * Variable editor. Folders gives names such as CNC01..CNC05, for tag names
 * like CNC:$machine.FeedRate (picked under $machine in the tree browser).
 * Tags gives ElementIds, for a query to read whole.
 */
export function VariableQueryEditor({ query, onChange, datasource }: Props) {
  const [objects, setObjects] = useState<ObjectOption[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string>();
  const [browsing, setBrowsing] = useState(false);

  useEffect(() => {
    let cancelled = false;
    datasource
      .getObjects()
      .then((list) => !cancelled && setObjects(list))
      .catch((err) => !cancelled && setError(err?.data?.message ?? err?.message ?? 'Could not load tags'))
      .finally(() => !cancelled && setLoading(false));
    return () => {
      cancelled = true;
    };
  }, [datasource]);

  const tree = useMemo(() => buildTree(withoutSystemTags(objects)), [objects]);
  const mode: VariableMode = query.variableMode ?? 'folders';
  const parents = useMemo(() => query.parentFolders ?? [], [query.parentFolders]);
  const elementIds = useMemo(() => query.elementIds ?? [], [query.elementIds]);

  const set = (patch: Partial<I3xQuery>) =>
    onChange({ ...query, refId: query.refId || 'variable', queryType: 'variable', variableMode: mode, ...patch });

  const folderOptions = useMemo(() => {
    const known = folderPaths(tree).map((f) => ({
      label: f.path,
      value: f.prefix,
      description: `${f.count} folder${f.count === 1 ? '' : 's'} under it`,
    }));
    const extra = parents.filter((p) => !known.some((k) => k.value === p)).map((p) => ({ label: p, value: p }));
    return [...known, ...extra];
  }, [tree, parents]);

  const tagOptions = useMemo(() => {
    const tags = objects
      .filter((o) => !o.isFolder)
      .map((o) => ({ label: o.displayName, value: o.elementId, description: o.elementId }));
    const extra = elementIds.filter((id) => !tags.some((t) => t.value === id)).map((id) => ({ label: id, value: id }));
    return [...tags, ...extra];
  }, [objects, elementIds]);

  // Values without other variables expanded, as a preview.
  const preview = useMemo(() => {
    if (mode === 'folders' ? parents.some(hasVariable) : elementIds.some(hasVariable)) {
      return 'depends on other variables';
    }
    const { text } = variableOptions(mode, tree, objects, parents, elementIds);
    return listOf(text, 6);
  }, [mode, tree, objects, parents, elementIds]);

  return (
    <Stack direction="column" gap={1}>
      <InlineField label="List" labelWidth={LABEL_WIDTH}>
        <RadioButtonGroup options={modes} value={mode} onChange={(v) => set({ variableMode: v })} />
      </InlineField>
      {mode === 'folders' ? (
        <InlineField
          label="Under"
          labelWidth={LABEL_WIDTH}
          invalid={!!error}
          error={error}
          tooltip="The parent folder or dataset. The variable lists the folders directly under it by name, such as CNC01, so tag names can read CNC:$machine.FeedRate. Can be another $variable."
        >
          <div style={{ width: 480 }}>
            <MultiCombobox
              aria-label="Parent folders"
              options={folderOptions}
              value={parents}
              loading={loading}
              createCustomValue
              customValueDescription="Use this folder or $variable"
              placeholder="Pick a dataset or folder"
              onChange={(sel) => set({ parentFolders: sel.map((s) => s.value).filter(Boolean) })}
            />
          </div>
        </InlineField>
      ) : (
        <InlineField
          label="Tags"
          labelWidth={LABEL_WIDTH}
          invalid={!!error}
          error={error}
          tooltip="The tags the variable holds: their names are shown, their ElementIds are the values. Pick under a $variable in the tree browser to follow another variable."
        >
          <Stack gap={1}>
            <Button
              variant="secondary"
              icon="folder-open"
              disabled={loading || !!error}
              onClick={() => setBrowsing(true)}
            >
              Tree browser
            </Button>
            <div style={{ width: 480 }}>
              <MultiCombobox
                aria-label="Tags"
                options={tagOptions}
                value={elementIds}
                loading={loading}
                createCustomValue
                customValueDescription="Use this ElementId"
                placeholder="Search or type tags"
                onChange={(sel) => set({ elementIds: sel.map((s) => s.value).filter(Boolean) })}
              />
            </div>
          </Stack>
        </InlineField>
      )}
      <InlineField label="Values now" labelWidth={LABEL_WIDTH}>
        <div style={{ alignSelf: 'center' }}>
          <Text color="secondary">{loading ? 'Loading…' : preview}</Text>
        </div>
      </InlineField>
      {browsing && (
        <TagBrowser
          isOpen
          objects={objects}
          variables={datasource.dashboardVariables()}
          selected={elementIds}
          onDismiss={() => setBrowsing(false)}
          onApply={(ids) => {
            setBrowsing(false);
            set({ elementIds: ids });
          }}
        />
      )}
    </Stack>
  );
}
