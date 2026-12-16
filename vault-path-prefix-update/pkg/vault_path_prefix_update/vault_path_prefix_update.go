package vault_path_prefix_update

import (
	"fmt"
	"log"
	"strings"

	"github.com/hashicorp/vault/api"
)

// mount describes the secrets engine that owns a given path, so reads and
// writes can be translated to the right KV v1/v2 endpoints.
type mount struct {
	path    string // mount path, e.g. "secret/"
	version string // "1" or "2"
	sub     string // path relative to the mount, normalized to "" or "foo/bar/"
}

func newClient(addr, token string) *api.Client {
	config := api.DefaultConfig()
	config.Address = addr
	client, err := api.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create Vault client for %s: %v", addr, err)
	}
	client.SetToken(token)
	return client
}

func findMount(client *api.Client, path string) (*mount, error) {
	mounts, err := client.Sys().ListMounts()
	if err != nil {
		return nil, fmt.Errorf("failed to list mounts: %w", err)
	}

	path = strings.TrimPrefix(path, "/")

	var best string
	for mountPath, m := range mounts {
		if m.Type != "kv" && m.Type != "generic" {
			continue
		}
		if path == strings.TrimSuffix(mountPath, "/") || strings.HasPrefix(path, mountPath) {
			if len(mountPath) > len(best) {
				best = mountPath
			}
		}
	}
	if best == "" {
		return nil, fmt.Errorf("no KV mount found for path %q", path)
	}

	version := "1"
	if v, ok := mounts[best].Options["version"]; ok && v == "2" {
		version = "2"
	}

	sub := strings.Trim(strings.TrimPrefix(path, best), "/")
	if sub != "" {
		sub += "/"
	}

	return &mount{path: best, version: version, sub: sub}, nil
}

func listPath(client *api.Client, m *mount, sub string) ([]string, error) {
	p := m.path + sub
	if m.version == "2" {
		p = m.path + "metadata/" + sub
	}

	secret, err := client.Logical().List(p)
	if err != nil {
		return nil, err
	}
	if secret == nil || secret.Data == nil {
		return nil, nil
	}

	rawKeys, ok := secret.Data["keys"].([]interface{})
	if !ok {
		return nil, nil
	}

	keys := make([]string, 0, len(rawKeys))
	for _, k := range rawKeys {
		keys = append(keys, k.(string))
	}
	return keys, nil
}

func readSecret(client *api.Client, m *mount, sub string) (map[string]interface{}, error) {
	readPath := m.path + sub
	if m.version == "2" {
		readPath = m.path + "data/" + sub
	}

	secret, err := client.Logical().Read(readPath)
	if err != nil {
		return nil, err
	}
	if secret == nil || secret.Data == nil {
		return nil, nil
	}

	if m.version == "2" {
		data, ok := secret.Data["data"].(map[string]interface{})
		if !ok || data == nil {
			return nil, nil
		}
		return data, nil
	}

	return secret.Data, nil
}

func writeSecret(client *api.Client, m *mount, sub string, data map[string]interface{}) error {
	writePath := m.path + sub
	body := data
	if m.version == "2" {
		writePath = m.path + "data/" + sub
		body = map[string]interface{}{"data": data}
	}

	_, err := client.Logical().Write(writePath, body)
	return err
}

// deleteSecret removes the secret completely (for KV v2 including all
// versions and metadata).
func deleteSecret(client *api.Client, m *mount, sub string) error {
	deletePath := m.path + sub
	if m.version == "2" {
		deletePath = m.path + "metadata/" + sub
	}

	_, err := client.Logical().Delete(deletePath)
	return err
}

// collectSecrets returns all secret paths (relative to dir) found
// recursively under dir.
func collectSecrets(client *api.Client, m *mount, dir string) []string {
	keys, err := listPath(client, m, dir)
	if err != nil {
		log.Fatalf("Failed to list %q: %v", m.path+dir, err)
	}

	var secrets []string
	for _, key := range keys {
		if strings.HasSuffix(key, "/") {
			for _, s := range collectSecrets(client, m, dir+key) {
				secrets = append(secrets, key+s)
			}
			continue
		}
		secrets = append(secrets, key)
	}
	return secrets
}

func VaultPathPrefixUpdate(addr, token, from, to string, deleteSource, dryRun bool) {
	client := newClient(addr, token)

	fromMount, err := findMount(client, from)
	if err != nil {
		log.Fatalf("Failed to resolve source mount: %v", err)
	}
	toMount, err := findMount(client, to)
	if err != nil {
		log.Fatalf("Failed to resolve target mount: %v", err)
	}

	fromFull := fromMount.path + fromMount.sub
	toFull := toMount.path + toMount.sub
	if strings.HasPrefix(fromFull, toFull) || strings.HasPrefix(toFull, fromFull) {
		log.Fatalf("Source %q and target %q must not overlap", fromFull, toFull)
	}

	secrets := collectSecrets(client, fromMount, fromMount.sub)
	if len(secrets) == 0 {
		fmt.Printf("No secrets found under %s\n", fromFull)
		return
	}

	for _, s := range secrets {
		src := fromMount.sub + s
		dst := toMount.sub + s

		if dryRun {
			suffix := ""
			if deleteSource {
				suffix = " (delete source)"
			}
			fmt.Printf("[dry-run] %s%s -> %s%s%s\n", fromMount.path, src, toMount.path, dst, suffix)
			continue
		}

		data, err := readSecret(client, fromMount, src)
		if err != nil {
			log.Fatalf("Failed to read secret %q: %v", fromMount.path+src, err)
		}
		if data == nil {
			// e.g. KV v2 secret whose latest version is deleted
			fmt.Printf("Skipping (no data): %s%s\n", fromMount.path, src)
			continue
		}

		fmt.Printf("%s%s -> %s%s\n", fromMount.path, src, toMount.path, dst)
		if err := writeSecret(client, toMount, dst, data); err != nil {
			log.Fatalf("Failed to write secret %q: %v", toMount.path+dst, err)
		}

		if deleteSource {
			if err := deleteSecret(client, fromMount, src); err != nil {
				log.Fatalf("Failed to delete secret %q: %v", fromMount.path+src, err)
			}
		}
	}

	fmt.Println("Done!")
}
