import { route } from './route';

export type { Route, RouteDefinition, RouteFormDefinition } from './route';

export const home = route('get', '/');
export const dashboard = route('get', '/dashboard');
export const login = route('get', '/login');
export const logout = route('post', '/logout');
export const register = route('get', '/register');
