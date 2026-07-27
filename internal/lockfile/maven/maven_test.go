package maven

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

const pomFixture = `<project>
  <parent>
    <groupId>com.acme</groupId>
    <artifactId>acme-parent</artifactId>
    <version>7.0.0</version>
  </parent>
  <artifactId>payments</artifactId>
  <properties>
    <serilog.version>4.2.0</serilog.version>
    <nested.version>${somewhere.else}</nested.version>
  </properties>
  <dependencyManagement>
    <dependencies>
      <dependency>
        <groupId>com.acme</groupId>
        <artifactId>acme-bom</artifactId>
        <version>1.0.0</version>
        <scope>import</scope>
      </dependency>
      <dependency>
        <groupId>org.slf4j</groupId>
        <artifactId>slf4j-api</artifactId>
        <version>2.0.13</version>
      </dependency>
    </dependencies>
  </dependencyManagement>
  <dependencies>
    <dependency>
      <groupId>com.google.guava</groupId>
      <artifactId>guava</artifactId>
      <version>33.2.1-jre</version>
    </dependency>
    <dependency>
      <groupId>org.slf4j</groupId>
      <artifactId>slf4j-api</artifactId>
    </dependency>
    <dependency>
      <groupId>ch.qos.logback</groupId>
      <artifactId>logback-classic</artifactId>
      <version>${serilog.version}</version>
      <scope>test</scope>
      <optional>true</optional>
    </dependency>
    <dependency>
      <groupId>com.acme</groupId>
      <artifactId>self-versioned</artifactId>
      <version>${project.version}</version>
    </dependency>
    <dependency>
      <groupId>com.acme</groupId>
      <artifactId>mystery</artifactId>
      <version>${nested.version}</version>
    </dependency>
    <dependency>
      <groupId>com.acme</groupId>
      <artifactId>ranged</artifactId>
      <version>[1.0,2.0)</version>
    </dependency>
    <dependency>
      <groupId>com.acme</groupId>
      <artifactId>legacy</artifactId>
      <version>1.0.0</version>
      <scope>system</scope>
      <systemPath>${basedir}/lib/legacy.jar</systemPath>
      <exclusions>
        <exclusion><artifactId>excluded</artifactId></exclusion>
      </exclusions>
    </dependency>
    <dependency>
      <groupId>bad group!</groupId>
      <artifactId>x</artifactId>
      <version>1.0.0</version>
    </dependency>
  </dependencies>
  <modules><module>core</module></modules>
  <profiles><profile><id>ci</id></profile></profiles>
</project>`

func testOptions() Options {
	return Options{
		CreatedAt: time.Date(2026, 7, 27, 17, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "maven tests", Version: "0.1.0"},
	}
}

func writePom(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pom.xml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func resourceNamed(t *testing.T, document *superec.Document, kind, name string) superec.Resource {
	t.Helper()
	for _, resource := range document.Resources {
		if resource.Kind == kind && resource.Name == name {
			return resource
		}
	}
	t.Fatalf("no %s resource named %q", kind, name)
	return superec.Resource{}
}

func edgeTo(t *testing.T, document *superec.Document, target string) superec.Relationship {
	t.Helper()
	for _, relationship := range document.Relationships {
		if relationship.To == target {
			return relationship
		}
	}
	t.Fatalf("no relationship to %q", target)
	return superec.Relationship{}
}

func TestExportMapsCoordinatesPolicyAndProperties(t *testing.T) {
	document, err := Export(writePom(t, pomFixture), testOptions())
	if err != nil {
		t.Fatal(err)
	}
	repository := resourceNamed(t, document, "repository", "com.acme:payments")
	if repository.Version != "7.0.0" || repository.Attributes["ecosystem"] != "maven" {
		t.Fatalf("repository = %#v", repository)
	}
	if document.Workspace.Name != "com.acme:payments" || document.Workspace.Root.SuggestedName != "payments" {
		t.Fatalf("workspace = %#v", document.Workspace)
	}

	guava := resourceNamed(t, document, "package", "com.google.guava:guava")
	guavaEdge := edgeTo(t, document, guava.ID)
	if guavaEdge.State != "declared" || guavaEdge.Scope != "compile" ||
		guavaEdge.Attributes["constraint"] != "33.2.1-jre" ||
		guava.Identifiers[0].Value != "pkg:maven/com.google.guava/guava@33.2.1-jre" {
		t.Fatalf("literal dependency = %#v / %#v", guavaEdge, guava)
	}

	slf4j := resourceNamed(t, document, "package", "org.slf4j:slf4j-api")
	slf4jEdge := edgeTo(t, document, slf4j.ID)
	if slf4jEdge.Attributes["central-policy"] != "dependency-management" ||
		slf4jEdge.Attributes["constraint"] != "2.0.13" {
		t.Fatalf("managed dependency = %#v", slf4jEdge.Attributes)
	}
	centralKind := false
	for _, entry := range slf4jEdge.Evidence {
		if entry.Kind == "central-version" && entry.Confidence == "high" {
			centralKind = true
		}
	}
	if !centralKind {
		t.Fatalf("managed evidence = %#v", slf4jEdge.Evidence)
	}

	logback := resourceNamed(t, document, "package", "ch.qos.logback:logback-classic")
	logbackEdge := edgeTo(t, document, logback.ID)
	if logbackEdge.Scope != "test" || logbackEdge.Attributes["optional"] != "true" ||
		logbackEdge.Attributes["constraint"] != "4.2.0" ||
		logbackEdge.Evidence[0].Confidence != "medium" {
		t.Fatalf("property dependency = %#v", logbackEdge)
	}

	selfVersioned := resourceNamed(t, document, "package", "com.acme:self-versioned")
	if edgeTo(t, document, selfVersioned.ID).Attributes["constraint"] != "7.0.0" {
		t.Fatal("project.version was not resolved")
	}

	mystery := resourceNamed(t, document, "package", "com.acme:mystery")
	mysteryEdge := edgeTo(t, document, mystery.ID)
	if mysteryEdge.Attributes["constraint"] != "${nested.version}" ||
		mysteryEdge.Evidence[0].Confidence != "low" {
		t.Fatalf("nested property must stay an expression: %#v", mysteryEdge)
	}

	ranged := resourceNamed(t, document, "package", "com.acme:ranged")
	if ranged.Version != "" || !strings.HasSuffix(ranged.Identifiers[0].Value, "/ranged") {
		t.Fatalf("range constraint must not become a pin: %#v", ranged)
	}
	if edgeTo(t, document, ranged.ID).Attributes["constraint"] != "[1.0,2.0)" {
		t.Fatal("range constraint lost")
	}

	var unresolved, features superec.Finding
	for _, finding := range document.Findings {
		switch finding.ID {
		case "finding:maven:unresolved-versions":
			unresolved = finding
		case "finding:maven:unrepresented-features":
			features = finding
		}
	}
	if unresolved.Attributes["count"] != "1" || !strings.Contains(unresolved.Attributes["samples"], "com.acme:mystery") {
		t.Fatalf("unresolved finding = %#v", unresolved.Attributes)
	}
	for _, expected := range []string{
		"modules:1", "profiles:1", "bom-imports:1", "exclusions:1",
		"system-paths:1", "parent-pom", "invalid-coordinates:1",
	} {
		if !strings.Contains(features.Attributes["features"], expected) {
			t.Fatalf("features missing %q: %s", expected, features.Attributes["features"])
		}
	}
}

func TestExportIsDeterministicAndHonorsOptions(t *testing.T) {
	dir := writePom(t, pomFixture)
	first, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	firstData, err := superec.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	secondData, err := superec.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstData, secondData) {
		t.Fatal("export is not deterministic")
	}
	named, err := Export(dir, Options{
		Name: "Custom", SuggestedRootName: "custom-root",
		CreatedAt: testOptions().CreatedAt, Generator: testOptions().Generator,
	})
	if err != nil {
		t.Fatal(err)
	}
	if named.Workspace.Name != "Custom" || named.Workspace.Root.SuggestedName != "custom-root" {
		t.Fatalf("workspace = %#v", named.Workspace)
	}
}

func TestExportFailsClosed(t *testing.T) {
	valid := writePom(t, pomFixture)
	zeroTime := testOptions()
	zeroTime.CreatedAt = time.Time{}
	if _, err := Export(valid, zeroTime); err == nil {
		t.Fatal("zero creation time accepted")
	}
	anonymous := testOptions()
	anonymous.Generator = superec.Generator{}
	if _, err := Export(valid, anonymous); err == nil {
		t.Fatal("anonymous generator accepted")
	}
	if _, err := Export(filepath.Join(t.TempDir(), "absent"), testOptions()); err == nil {
		t.Fatal("absent directory accepted")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(file, testOptions()); err == nil {
		t.Fatal("non-directory accepted")
	}
	if _, err := Export(t.TempDir(), testOptions()); err == nil {
		t.Fatal("missing pom accepted")
	}
	pomDirectory := t.TempDir()
	if err := os.MkdirAll(filepath.Join(pomDirectory, "pom.xml"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(pomDirectory, testOptions()); err == nil {
		t.Fatal("unreadable pom accepted")
	}
	if _, err := Export(writePom(t, "<project"), testOptions()); err == nil {
		t.Fatal("invalid XML accepted")
	}
	if _, err := Export(writePom(t, "<project>"+strings.Repeat(" ", maxPomBytes)+"</project>"), testOptions()); err == nil {
		t.Fatal("oversized pom accepted")
	}
	if _, err := Export(writePom(t, "<project><groupId>a</groupId></project>"), testOptions()); err == nil {
		t.Fatal("missing artifactId accepted")
	}
	if _, err := Export(writePom(t, "<project><artifactId>a</artifactId></project>"), testOptions()); err == nil {
		t.Fatal("missing groupId accepted")
	}
}

func TestHelperContracts(t *testing.T) {
	properties := map[string]string{"good": "1.2.3", "nested": "${other}", "blank": ""}
	cases := []struct {
		expression string
		constraint string
		confidence string
		resolved   bool
	}{
		{"", "", "low", false},
		{"1.0.0", "1.0.0", "high", true},
		{"${good}", "1.2.3", "medium", true},
		{"${nested}", "${nested}", "low", false},
		{"${blank}", "${blank}", "low", false},
		{"${missing}", "${missing}", "low", false},
		{"${}", "${}", "low", false},
		{"${good}-x", "${good}-x", "low", false},
	}
	for _, testCase := range cases {
		constraint, confidence, resolved := resolveExpression(testCase.expression, properties)
		if constraint != testCase.constraint || confidence != testCase.confidence || resolved != testCase.resolved {
			t.Fatalf("resolveExpression(%q) = %q %q %t", testCase.expression, constraint, confidence, resolved)
		}
	}
	for value, expected := range map[string]bool{
		"com.acme":               true,
		"guava_2":                true,
		"":                       false,
		"bad group!":             false,
		strings.Repeat("a", 201): false,
	} {
		if actual := isCoordinate(value); actual != expected {
			t.Fatalf("isCoordinate(%q) = %t, want %t", value, actual, expected)
		}
	}
	if coalesce("", " x ", "y") != "x" || coalesce("", "  ") != "" {
		t.Fatal("coalesce contract broken")
	}
	list := appendBounded([]string{"a"}, "b", 1)
	if len(list) != 1 {
		t.Fatalf("appendBounded overflowed: %v", list)
	}
}
