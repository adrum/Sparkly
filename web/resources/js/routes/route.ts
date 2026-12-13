type Method = 'get' | 'post' | 'put' | 'patch' | 'delete';

export type RouteDefinition<M extends Method = Method> = {
  url: string;
  method: M;
};

export type RouteFormDefinition<M extends Method = Method> = {
  action: string;
  method: M;
};

export type RouteQueryOptions = {
  query?: Record<string, string | number | boolean | null | undefined>;
};

export type Route<M extends Method = Method> = {
  (options?: RouteQueryOptions): RouteDefinition<M>;
  url: (options?: RouteQueryOptions) => string;
  form: (options?: RouteQueryOptions) => RouteFormDefinition<M>;
  definition: RouteDefinition<M>;
};

function withQuery(path: string, options?: RouteQueryOptions): string {
  const params = new URLSearchParams();

  Object.entries(options?.query ?? {}).forEach(([key, value]) => {
    if (value === null || value === undefined) {
      return;
    }

    params.set(
      key,
      value === true ? '1' : value === false ? '0' : String(value),
    );
  });

  const query = params.toString();

  return query ? `${path}?${query}` : path;
}

export function route<M extends Method>(method: M, path: string): Route<M> {
  const url = (options?: RouteQueryOptions) => withQuery(path, options);

  return Object.assign(
    (options?: RouteQueryOptions): RouteDefinition<M> => ({
      url: url(options),
      method,
    }),
    {
      url,
      form: (options?: RouteQueryOptions): RouteFormDefinition<M> => ({
        action: url(options),
        method,
      }),
      definition: { url: path, method },
    },
  );
}

type Param = string | number;

export type ParamRoute<M extends Method = Method> = {
  (param: Param, options?: RouteQueryOptions): RouteDefinition<M>;
  url: (param: Param, options?: RouteQueryOptions) => string;
  form: (param: Param, options?: RouteQueryOptions) => RouteFormDefinition<M>;
};

/**
 * A route with one `{placeholder}` in its path, such as `/apps/{app}`.
 */
export function paramRoute<M extends Method>(
  method: M,
  path: string,
): ParamRoute<M> {
  const url = (param: Param, options?: RouteQueryOptions) =>
    withQuery(
      path.replace(/\{[^}]+\}/, encodeURIComponent(String(param))),
      options,
    );

  return Object.assign(
    (param: Param, options?: RouteQueryOptions): RouteDefinition<M> => ({
      url: url(param, options),
      method,
    }),
    {
      url,
      form: (param: Param, options?: RouteQueryOptions) => ({
        action: url(param, options),
        method,
      }),
    },
  );
}
