import { initializeApp } from 'firebase/app';
import {
	GoogleAuthProvider,
	getAuth,
	onAuthStateChanged,
	signInWithPopup,
	signOut,
	type Auth,
	type User
} from 'firebase/auth';
import { loadConfig } from './config.ts';

class AuthState {
	user = $state<User | null>(null);
	ready = $state(false);
	error = $state('');
	#auth: Auth | null = null;

	async init() {
		try {
			this.#auth = getAuth(initializeApp(await loadConfig()));
			onAuthStateChanged(this.#auth, (u) => {
				this.user = u;
				this.ready = true;
			});
		} catch (e) {
			this.error = 'Sign-in is not configured.';
			this.ready = true;
			console.error(e);
		}
	}

	async signIn() {
		if (!this.#auth) return;
		this.error = '';
		try {
			await signInWithPopup(this.#auth, new GoogleAuthProvider());
		} catch (e) {
			const code = (e as { code?: string }).code ?? '';
			this.error =
				code === 'auth/unauthorized-domain'
					? 'This address is not allowed for sign-in yet.'
					: code === 'auth/popup-blocked' || code === 'auth/popup-closed-by-user'
						? 'The sign-in window was blocked or closed. Open this page in Chrome or Safari and try again.'
						: 'Sign-in failed. Try again.';
		}
	}

	async signOut() {
		if (this.#auth) await signOut(this.#auth);
	}

	async token(): Promise<string> {
		if (!this.user) throw new Error('not signed in');
		return this.user.getIdToken();
	}
}

export const auth = new AuthState();
