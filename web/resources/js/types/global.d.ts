import type { Auth } from '@/types/auth';

declare module 'react' {
  interface InputHTMLAttributes<T> {
    passwordrules?: string;
  }
}

declare module '@inertiajs/core' {
  export interface InertiaConfig {
    sharedPageProps: {
      name: string;
      auth: Auth;
      sidebarOpen: boolean;
      loginProviders: { name: string; label: string; logo: string }[];
      canRegister: boolean;
      passwordLogin: boolean;
      [key: string]: unknown;
    };
  }
}
