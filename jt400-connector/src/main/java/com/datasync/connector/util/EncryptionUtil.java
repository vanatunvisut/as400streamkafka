package com.datasync.connector.util;

import javax.crypto.Cipher;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.SecretKeySpec;
import java.nio.charset.StandardCharsets;
import java.security.SecureRandom;
import java.util.Arrays;
import java.util.Base64;

/**
 * Encryption utilities compatible with Go's AES-256-GCM implementation.
 * <p>
 * Go format: Base64(nonce[12] + ciphertext + tag[16])
 * Java GCM: nonce[12] + ciphertext_with_tag (tag is appended to ciphertext)
 */
public class EncryptionUtil {

    private static final int GCM_NONCE_LENGTH = 12; // 96 bits
    private static final int GCM_TAG_LENGTH = 128;  // 128 bits
    private static final String ALGORITHM = "AES";
    private static final String TRANSFORMATION = "AES/GCM/NoPadding";

    private EncryptionUtil() {
        // Utility class
    }

    /**
     * Decrypts ciphertext encrypted by Go's AES-256-GCM implementation.
     *
     * @param ciphertext Base64-encoded ciphertext (nonce + encrypted data + tag)
     * @param key        32-byte encryption key as string
     * @return Decrypted plaintext
     * @throws Exception if decryption fails
     */
    public static String decrypt(String ciphertext, String key) throws Exception {
        byte[] keyBytes = key.getBytes(StandardCharsets.UTF_8);
        if (keyBytes.length != 32) {
            throw new IllegalArgumentException("Encryption key must be 32 bytes");
        }

        byte[] data = Base64.getDecoder().decode(ciphertext);
        if (data.length < GCM_NONCE_LENGTH) {
            throw new IllegalArgumentException("Ciphertext too short");
        }

        // Extract nonce (first 12 bytes)
        byte[] nonce = Arrays.copyOfRange(data, 0, GCM_NONCE_LENGTH);

        // Extract ciphertext + tag (remaining bytes)
        byte[] ciphertextBytes = Arrays.copyOfRange(data, GCM_NONCE_LENGTH, data.length);

        SecretKeySpec secretKey = new SecretKeySpec(keyBytes, ALGORITHM);
        GCMParameterSpec gcmSpec = new GCMParameterSpec(GCM_TAG_LENGTH, nonce);

        Cipher cipher = Cipher.getInstance(TRANSFORMATION);
        cipher.init(Cipher.DECRYPT_MODE, secretKey, gcmSpec);

        byte[] plaintext = cipher.doFinal(ciphertextBytes);
        return new String(plaintext, StandardCharsets.UTF_8);
    }

    /**
     * Encrypts plaintext using AES-256-GCM, compatible with Go implementation.
     *
     * @param plaintext The text to encrypt
     * @param key       32-byte encryption key as string
     * @return Base64-encoded ciphertext (nonce + encrypted data + tag)
     * @throws Exception if encryption fails
     */
    public static String encrypt(String plaintext, String key) throws Exception {
        byte[] keyBytes = key.getBytes(StandardCharsets.UTF_8);
        if (keyBytes.length != 32) {
            throw new IllegalArgumentException("Encryption key must be 32 bytes");
        }

        // Generate random nonce
        byte[] nonce = new byte[GCM_NONCE_LENGTH];
        SecureRandom random = new SecureRandom();
        random.nextBytes(nonce);

        SecretKeySpec secretKey = new SecretKeySpec(keyBytes, ALGORITHM);
        GCMParameterSpec gcmSpec = new GCMParameterSpec(GCM_TAG_LENGTH, nonce);

        Cipher cipher = Cipher.getInstance(TRANSFORMATION);
        cipher.init(Cipher.ENCRYPT_MODE, secretKey, gcmSpec);

        byte[] ciphertextWithTag = cipher.doFinal(plaintext.getBytes(StandardCharsets.UTF_8));

        // Combine nonce + ciphertext (matches Go's gcm.Seal which prepends nonce)
        byte[] result = new byte[nonce.length + ciphertextWithTag.length];
        System.arraycopy(nonce, 0, result, 0, nonce.length);
        System.arraycopy(ciphertextWithTag, 0, result, nonce.length, ciphertextWithTag.length);

        return Base64.getEncoder().encodeToString(result);
    }
}
