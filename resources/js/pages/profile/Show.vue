<script setup lang="ts">
import { Head, Link, useForm, usePage } from '@inertiajs/vue3';
import { ArrowLeft, KeyRound, Upload, User } from 'lucide-vue-next';
import { computed, ref } from 'vue';

const page = usePage();
const user = computed(
    () => (page.props.auth as { user?: { name: string; email: string; avatar?: string | null } } | undefined)?.user,
);

const userInitials = computed(() => {
    const name = user.value?.name?.trim() || user.value?.email || 'U';
    const parts = name.split(/\s+/).filter(Boolean);
    if (parts.length >= 2) {
        return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
    }
    return name.slice(0, 2).toUpperCase();
});

const infoForm = useForm({
    name: user.value?.name ?? '',
    email: user.value?.email ?? '',
});
const infoSaved = ref(false);

function submitInfo() {
    infoForm.patch('/profile', {
        preserveScroll: true,
        onSuccess: () => {
            infoSaved.value = true;
            setTimeout(() => (infoSaved.value = false), 2000);
        },
    });
}

const passwordForm = useForm({
    current_password: '',
    password: '',
    password_confirmation: '',
});
const passwordSaved = ref(false);

function submitPassword() {
    passwordForm.patch('/profile/password', {
        preserveScroll: true,
        onSuccess: () => {
            passwordForm.reset();
            passwordSaved.value = true;
            setTimeout(() => (passwordSaved.value = false), 2000);
        },
    });
}

const avatarForm = useForm<{ avatar: File | null }>({
    avatar: null,
});
const avatarInput = ref<HTMLInputElement | null>(null);
const avatarPreview = ref<string | null>(null);

function onAvatarChange(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0] ?? null;
    avatarForm.avatar = file;
    if (file) {
        avatarPreview.value = URL.createObjectURL(file);
    }
}

function submitAvatar() {
    if (!avatarForm.avatar) return;
    avatarForm.post('/profile/avatar', {
        forceFormData: true,
        preserveScroll: true,
        onSuccess: () => {
            avatarForm.reset();
            avatarPreview.value = null;
        },
    });
}
</script>

<template>
    <Head title="Profile — Scratch" />

    <div class="min-h-screen bg-[#1a1b26] text-[#c0caf5]">
        <header class="border-b border-[#414868] bg-[#16161e] px-4 py-3 shadow-sm sm:px-6 sm:py-4">
            <div class="mx-auto flex max-w-3xl items-center justify-between">
                <Link
                    href="/"
                    class="inline-flex items-center justify-center gap-2 rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-3 py-2 font-mono text-xs leading-none text-[#a9b1d6] shadow-sm transition-colors hover:border-[#7aa2f7] hover:text-[#7aa2f7] active:translate-y-px active:border-b"
                >
                    <ArrowLeft class="h-3.5 w-3.5" />
                    <span>Back to Scratch</span>
                </Link>

                <span class="font-mono text-xs font-semibold uppercase tracking-widest text-[#7aa2f7]">
                    Profile Settings
                </span>
            </div>
        </header>

        <main class="mx-auto max-w-3xl space-y-6 px-6 py-8">
            <!-- Profile Card: Avatar + Personal Info -->
            <section class="rounded-md border border-[#414868] bg-[#16161e] p-6 shadow-md">
                <div class="mb-5 flex items-center gap-2 border-b border-[#414868] pb-3">
                    <User class="h-3.5 w-3.5 text-[#7aa2f7]" />
                    <h2 class="font-mono text-xs font-semibold uppercase tracking-widest text-[#c0caf5]">
                        Profile &amp; Personal Information
                    </h2>
                </div>

                <div class="flex flex-col gap-6 md:flex-row">
                    <!-- Column 1: Avatar + Choose / Upload buttons -->
                    <div
                        class="flex w-36 shrink-0 flex-col items-center gap-2.5 self-center md:w-42 md:self-start md:border-r md:border-[#414868] md:pr-6"
                    >
                        <div
                            class="flex h-36 w-36 shrink-0 items-center justify-center overflow-hidden rounded-md border border-[#7aa2f7]/60 bg-[#1a1b26] font-mono text-2xl font-bold text-[#7aa2f7] shadow-sm"
                        >
                            <img
                                v-if="avatarPreview || user?.avatar"
                                :src="avatarPreview || user?.avatar || ''"
                                :alt="user?.name"
                                class="h-full w-full object-cover"
                            />
                            <span v-else>{{ userInitials }}</span>
                        </div>

                        <input
                            ref="avatarInput"
                            type="file"
                            accept="image/png,image/jpeg,image/webp"
                            class="hidden"
                            @change="onAvatarChange"
                        />

                        <div class="grid w-36 grid-cols-2 gap-1.5">
                            <button
                                type="button"
                                class="inline-flex items-center justify-center rounded-md border border-[#414868] border-b-2 bg-[#1a1b26] px-2 py-1.5 font-mono text-[10px] leading-none uppercase tracking-wider text-[#c0caf5] shadow-sm transition-colors hover:border-[#7aa2f7] hover:text-[#7aa2f7] active:translate-y-px active:border-b"
                                @click="avatarInput?.click()"
                            >
                                Choose
                            </button>
                            <button
                                type="button"
                                :disabled="!avatarForm.avatar || avatarForm.processing"
                                class="inline-flex items-center justify-center gap-1 rounded-md border border-[#bb9af7] border-b-2 border-b-[#565f89] bg-[#bb9af7] px-2 py-1.5 font-mono text-[10px] font-bold leading-none uppercase tracking-wider text-[#1a1b26] shadow-sm transition-all hover:opacity-90 active:translate-y-px active:border-b disabled:opacity-40"
                                @click="submitAvatar"
                            >
                                <Upload class="h-3 w-3 shrink-0" />
                                <span>{{ avatarForm.processing ? '...' : 'Upload' }}</span>
                            </button>
                        </div>

                        <p
                            v-if="avatarForm.errors.avatar"
                            class="w-36 text-center font-mono text-[11px] text-[#f7768e]"
                        >
                            {{ avatarForm.errors.avatar }}
                        </p>
                    </div>

                    <!-- Column 2: Name & Email -->
                    <form class="flex flex-1 flex-col justify-between space-y-4" @submit.prevent="submitInfo">
                        <div class="space-y-4">
                            <div>
                                <label
                                    for="profile-name"
                                    class="mb-1.5 block font-mono text-[10px] font-semibold uppercase tracking-widest text-[#7aa2f7]"
                                >
                                    Name
                                </label>
                                <input
                                    id="profile-name"
                                    v-model="infoForm.name"
                                    type="text"
                                    required
                                    class="w-full rounded-md border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] focus:border-[#7aa2f7] focus:outline-none"
                                />
                                <p v-if="infoForm.errors.name" class="mt-1 font-mono text-xs text-[#f7768e]">
                                    {{ infoForm.errors.name }}
                                </p>
                            </div>

                            <div>
                                <label
                                    for="profile-email"
                                    class="mb-1.5 block font-mono text-[10px] font-semibold uppercase tracking-widest text-[#7dcfff]"
                                >
                                    Email
                                </label>
                                <input
                                    id="profile-email"
                                    v-model="infoForm.email"
                                    type="email"
                                    required
                                    class="w-full rounded-md border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] focus:border-[#7dcfff] focus:outline-none"
                                />
                                <p v-if="infoForm.errors.email" class="mt-1 font-mono text-xs text-[#f7768e]">
                                    {{ infoForm.errors.email }}
                                </p>
                            </div>
                        </div>

                        <div class="flex items-center justify-end gap-3 pt-2">
                            <span v-if="infoSaved" class="font-mono text-xs text-[#9ece6a]">Saved!</span>
                            <button
                                type="submit"
                                :disabled="infoForm.processing"
                                class="inline-flex items-center justify-center rounded-md border border-[#7aa2f7] border-b-2 border-b-[#565f89] bg-[#7aa2f7] px-4 py-2 font-mono text-xs font-bold leading-none uppercase tracking-wider text-[#1a1b26] shadow-sm transition-all hover:border-[#7dcfff] hover:bg-[#7dcfff] active:translate-y-px active:border-b disabled:opacity-50"
                            >
                                {{ infoForm.processing ? 'Saving...' : 'Save Info' }}
                            </button>
                        </div>
                    </form>
                </div>
            </section>

            <!-- Change Password Section -->
            <section class="rounded-md border border-[#414868] bg-[#16161e] p-6 shadow-md">
                <div class="mb-4 flex items-center gap-2 border-b border-[#414868] pb-3">
                    <KeyRound class="h-3.5 w-3.5 text-[#e0af68]" />
                    <h2 class="font-mono text-xs font-semibold uppercase tracking-widest text-[#c0caf5]">
                        Change Password
                    </h2>
                </div>

                <form class="space-y-4" @submit.prevent="submitPassword">
                    <div>
                        <label
                            for="current-password"
                            class="mb-1.5 block font-mono text-[10px] font-semibold uppercase tracking-widest text-[#e0af68]"
                        >
                            Current Password
                        </label>
                        <input
                            id="current-password"
                            v-model="passwordForm.current_password"
                            type="password"
                            required
                            autocomplete="current-password"
                            class="w-full rounded-md border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] focus:border-[#e0af68] focus:outline-none"
                        />
                        <p v-if="passwordForm.errors.current_password" class="mt-1 font-mono text-xs text-[#f7768e]">
                            {{ passwordForm.errors.current_password }}
                        </p>
                    </div>

                    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                        <div>
                            <label
                                for="new-password"
                                class="mb-1.5 block font-mono text-[10px] font-semibold uppercase tracking-widest text-[#9ece6a]"
                            >
                                New Password
                            </label>
                            <input
                                id="new-password"
                                v-model="passwordForm.password"
                                type="password"
                                required
                                autocomplete="new-password"
                                class="w-full rounded-md border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] focus:border-[#9ece6a] focus:outline-none"
                            />
                            <p v-if="passwordForm.errors.password" class="mt-1 font-mono text-xs text-[#f7768e]">
                                {{ passwordForm.errors.password }}
                            </p>
                        </div>

                        <div>
                            <label
                                for="confirm-password"
                                class="mb-1.5 block font-mono text-[10px] font-semibold uppercase tracking-widest text-[#9ece6a]"
                            >
                                Confirm New Password
                            </label>
                            <input
                                id="confirm-password"
                                v-model="passwordForm.password_confirmation"
                                type="password"
                                required
                                autocomplete="new-password"
                                class="w-full rounded-md border border-[#414868] bg-[#1a1b26] px-3 py-2 font-mono text-sm text-[#c0caf5] focus:border-[#9ece6a] focus:outline-none"
                            />
                        </div>
                    </div>

                    <div class="flex items-center justify-end gap-3">
                        <span v-if="passwordSaved" class="font-mono text-xs text-[#9ece6a]">Password updated!</span>
                        <button
                            type="submit"
                            :disabled="passwordForm.processing"
                            class="inline-flex items-center justify-center rounded-md border border-[#e0af68] border-b-2 border-b-[#565f89] bg-[#e0af68] px-4 py-2 font-mono text-xs font-bold leading-none uppercase tracking-wider text-[#1a1b26] shadow-sm transition-all hover:opacity-90 active:translate-y-px active:border-b disabled:opacity-50"
                        >
                            {{ passwordForm.processing ? 'Updating...' : 'Update Password' }}
                        </button>
                    </div>
                </form>
            </section>
        </main>
    </div>
</template>
