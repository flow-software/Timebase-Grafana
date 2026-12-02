import { createDataFrame, CustomVariableSupport, DataQueryRequest, DataQueryResponse, FieldType } from '@grafana/data';
import { getTemplateSrv } from '@grafana/runtime';
import { from, Observable } from 'rxjs';

import type { DataSource } from './datasource';
import { VariableQueryEditor } from './components/VariableQueryEditor';
import { buildTree } from './tree';
import { I3xQuery } from './types';
import { variableOptions, withoutSystemTags } from './variables';

/**
 * Dashboard variables from the Historian: the folders under a parent (every
 * machine under CNC, including ones added later), or a set of tags.
 */
export class HistorianVariableSupport extends CustomVariableSupport<DataSource, I3xQuery> {
  editor = VariableQueryEditor;

  constructor(private readonly datasource: DataSource) {
    super();
  }

  query(request: DataQueryRequest<I3xQuery>): Observable<DataQueryResponse> {
    return from(this.values(request.targets[0], request));
  }

  private async values(q: I3xQuery, request: DataQueryRequest<I3xQuery>): Promise<DataQueryResponse> {
    const objects = withoutSystemTags(await this.datasource.getObjects());
    const srv = getTemplateSrv();
    const parents = (q.parentFolders ?? []).flatMap((p) =>
      srv
        .replace(p, request.scopedVars, (v: string | string[]) => (Array.isArray(v) ? v.join('\u001f') : v))
        .split('\u001f')
    );
    const elementIds = this.datasource.applyTemplateVariables(q, request.scopedVars).elementIds ?? [];
    const { text, value } = variableOptions(
      q.variableMode ?? 'folders',
      buildTree(objects),
      objects,
      parents,
      elementIds
    );
    return {
      data: [
        createDataFrame({
          refId: q.refId,
          fields: [
            { name: 'text', type: FieldType.string, values: text },
            { name: 'value', type: FieldType.string, values: value },
          ],
        }),
      ],
    };
  }
}
