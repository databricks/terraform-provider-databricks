package repos

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetGitProviderFromUrl(t *testing.T) {
	assert.Equal(t, "bitbucketCloud", GetGitProviderFromUrl("https://user@bitbucket.org/user/repo.git"))
	assert.Equal(t, "gitHub", GetGitProviderFromUrl("https://github.com//user/repo.git"))
	assert.Equal(t, "azureDevOpsServices", GetGitProviderFromUrl("https://user@dev.azure.com/user/project/_git/repo"))
	assert.Equal(t, "", GetGitProviderFromUrl("https://abc/user/repo.git"))
	assert.Equal(t, "", GetGitProviderFromUrl("ewfgwergfwe"))
	assert.Equal(t, "awsCodeCommit", GetGitProviderFromUrl("https://git-codecommit.us-east-2.amazonaws.com/v1/repos/MyDemoRepo"))
}
