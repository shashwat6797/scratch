<script setup lang="ts">
import { Head, Link, useForm } from '@inertiajs/vue3';

import logo from '../../../images/logo.svg';

const form = useForm({
    name: '',
    email: '',
    password: '',
    password_confirmation: '',
});

function submit() {
    form.post('/register', {
        onFinish: () => form.reset('password', 'password_confirmation'),
    });
}
</script>

<template>
    <Head title="Register — Scratch" />

    <div class="flex min-h-screen items-center justify-center bg-[#1a1b26] px-4 text-[#c0caf5]">
        <div class="w-full max-w-md border border-[#414868] bg-[#16161e] p-8 shadow-2xl">
            <div class="mb-6 border-b border-[#414868] pb-4">
                <div class="flex items-center gap-2 font-mono text-xs uppercase tracking-widest text-[#9ece6a]">
                    <img :src="logo" alt="Scratch" class="h-4 w-4 shrink-0" />
                    <span>Scratch</span>
                </div>
                <h1 class="mt-2 text-xl font-semibold tracking-tight text-[#c0caf5]">Create your vault</h1>
                <p class="mt-1 text-xs text-[#9aa5ce]">All snippets are strictly scoped to your account.</p>
            </div>

            <form class="space-y-4" @submit.prevent="submit">
                <div>
                    <label for="name" class="mb-1.5 block font-mono text-xs uppercase tracking-wider text-[#a9b1d6]">
                        Name
                    </label>
                    <input
                        id="name"
                        v-model="form.name"
                        type="text"
                        required
                        autofocus
                        autocomplete="name"
                        class="w-full border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] placeholder-[#565f89] transition-colors focus:border-[#7aa2f7] focus:outline-none"
                        placeholder="Ada Lovelace"
                    />
                    <p v-if="form.errors.name" class="mt-1 font-mono text-xs text-[#f7768e]">
                        {{ form.errors.name }}
                    </p>
                </div>

                <div>
                    <label for="email" class="mb-1.5 block font-mono text-xs uppercase tracking-wider text-[#a9b1d6]">
                        Email
                    </label>
                    <input
                        id="email"
                        v-model="form.email"
                        type="email"
                        required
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
                        autocomplete="new-password"
                        class="w-full border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] placeholder-[#565f89] transition-colors focus:border-[#7aa2f7] focus:outline-none"
                        placeholder="Min 8 characters"
                    />
                    <p v-if="form.errors.password" class="mt-1 font-mono text-xs text-[#f7768e]">
                        {{ form.errors.password }}
                    </p>
                </div>

                <div>
                    <label
                        for="password_confirmation"
                        class="mb-1.5 block font-mono text-xs uppercase tracking-wider text-[#a9b1d6]"
                    >
                        Confirm Password
                    </label>
                    <input
                        id="password_confirmation"
                        v-model="form.password_confirmation"
                        type="password"
                        required
                        autocomplete="new-password"
                        class="w-full border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] placeholder-[#565f89] transition-colors focus:border-[#7aa2f7] focus:outline-none"
                        placeholder="••••••••"
                    />
                </div>

                <button
                    type="submit"
                    :disabled="form.processing"
                    class="w-full border border-[#9ece6a] bg-[#9ece6a] px-4 py-2 font-mono text-xs font-semibold uppercase tracking-wider text-[#1a1b26] transition-all hover:bg-[#73daca] hover:border-[#73daca] active:translate-y-px disabled:opacity-50"
                >
                    {{ form.processing ? 'Creating Vault...' : 'Create Account' }}
                </button>
            </form>

            <div class="mt-6 border-t border-[#414868] pt-4 text-center text-xs text-[#9aa5ce]">
                Already have an account?
                <Link href="/login" class="font-mono text-[#7dcfff] underline-offset-4 hover:underline"> Sign in </Link>
            </div>
        </div>
    </div>
</template>
