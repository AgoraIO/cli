class AgoraCli < Formula
  desc "Command-line tool for Agora developer onboarding"
  homepage "https://github.com/AgoraIO/cli"
  version "0.2.12"
  license "MIT"

  digests = {
    "darwin_amd64" => "c59f80e88998cc20d4ea9bac04df97a3a2b9d7681bdfa6b40c18dc9bcd9d5cb9",
    "darwin_arm64" => "e12022019a48397963002fc3da2aaa8db5e3d1e8baf93f01337a03458ef4a100",
    "linux_amd64" => "a3787dfc69d1fad3501e97262aecefbeb66ebbadc5ac24bef0e10871557c6921",
    "linux_arm64" => "5bc7cfa38b8def1cdb4179611a79bf61a5604322507cb89d8bfba6dfbbc6c78c",
  }
  platform = nil
  on_macos do
    on_arm   { platform = "darwin_arm64" }
    on_intel { platform = "darwin_amd64" }
  end
  on_linux do
    on_arm   { platform = "linux_arm64" }
    on_intel { platform = "linux_amd64" }
  end
  archive = "v#{version}/agora-cli_v#{version}_#{platform}.tar.gz"
  url "https://dl.agora.io/cli/releases/#{archive}"
  mirror "https://github.com/AgoraIO/cli/releases/download/#{archive}"
  sha256 digests.fetch(platform)

  def install
    bin.install "agora"
  end

  test do
    assert_equal version.to_s, JSON.parse(shell_output("#{bin}/agora version --json")).fetch("data").fetch("version")
  end
end
