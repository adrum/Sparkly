import { paramRoute } from '../../route';

export const store = paramRoute('post', '/apps/{app}/watch');
export const destroy = paramRoute('delete', '/apps/{app}/watch');
