<script setup lang="ts">
import { Head, Link, useForm } from '@inertiajs/vue3';

import logo from '../../../images/logo.svg';

const form = useForm({
    email: '',
    password: '',
    remember: false,
});

function submit() {
    form.post('/login', {
        onFinish: () => form.reset('password'),
    });
}
</script>

<template>
    <Head title="Sign In — Scratch" />

    <div class="flex min-h-screen items-center justify-center bg-[#1a1b26] px-4 text-[#c0caf5]">
        <div class="w-full max-w-md border border-[#414868] bg-[#16161e] p-5 shadow-2xl sm:p-8">
            <div class="mb-6 border-b border-[#414868] pb-4">
                <div class="flex items-center gap-2 font-mono text-xs uppercase tracking-widest text-[#7aa2f7]">
                    <img :src="logo" alt="Scratch" class="h-4 w-4 shrink-0" />
                    <span>Scratch</span>
                </div>
                <h1 class="mt-2 text-xl font-semibold tracking-tight text-[#c0caf5]">Sign in to your vault</h1>
                <p class="mt-1 text-xs text-[#9aa5ce]">Private, searchable developer scratchpad.</p>
            </div>

            <form class="space-y-4" @submit.prevent="submit">
                <div>
                    <label for="email" class="mb-1.5 block font-mono text-xs uppercase tracking-wider text-[#a9b1d6]">
                        Email
                    </label>
                    <input
                        id="email"
                        v-model="form.email"
                        type="email"
                        required
                        autofocus
                        autocomplete="email"
                        class="w-full border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] placeholder-[#565f89] transition-colors focus:border-[#7aa2f7] focus:outline-none"
                        placeholder="dev@example.com"
                    />
                    <p v-if="form.errors.email" class="mt-1 font-mono text-xs text-[#f7768e]">
                        {{ form.errors.email }}
                    </p>
                </div>

                <div>
                    <label
                        for="password"
                        class="mb-1.5 block font-mono text-xs uppercase tracking-wider text-[#a9b1d6]"
                    >
                        Password
                    </label>
                    <input
                        id="password"
                        v-model="form.password"
                        type="password"
                        required
                        autocomplete="current-password"
                        class="w-full border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] placeholder-[#565f89] transition-colors focus:border-[#7aa2f7] focus:outline-none"
                        placeholder="••••••••"
                    />
                    <p v-if="form.errors.password" class="mt-1 font-mono text-xs text-[#f7768e]">
                        {{ form.errors.password }}
                    </p>
                </div>

                <label class="flex cursor-pointer items-center gap-2 text-xs text-[#9aa5ce]">
                    <input
                        v-model="form.remember"
                        type="checkbox"
                        class="h-3.5 w-3.5 border border-[#414868] bg-[#1a1b26] accent-[#7aa2f7]"
                    />
                    <span>Keep me signed in</span>
                </label>

                <button
                    type="submit"
                    :disabled="form.processing"
                    class="w-full border border-[#7aa2f7] bg-[#7aa2f7] px-4 py-2 font-mono text-xs font-semibold uppercase tracking-wider text-[#1a1b26] transition-all hover:bg-[#7dcfff] hover:border-[#7dcfff] active:translate-y-px disabled:opacity-50"
                >
                    {{ form.processing ? 'Authenticating...' : 'Sign In' }}
                </button>
            </form>

            <div class="mt-6 border-t border-[#414868] pt-4 text-center text-xs text-[#9aa5ce]">
                No vault yet?
                <Link href="/register" class="font-mono text-[#7dcfff] underline-offset-4 hover:underline">
                    Create an account
                </Link>
            </div>
        </div>
    </div>
</template>
